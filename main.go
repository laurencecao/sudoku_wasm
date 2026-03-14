package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"syscall/js"
	"time"
)

// Board 表示 9x9 数独棋盘
type Board [9][9]int

// SolverResult 表示求解结果
type SolverResult struct {
	Solved    bool    `json:"solved"`
	Board     Board   `json:"board"`
	Time      float64 `json:"time"`
	Algorithm string  `json:"algorithm"`
}

// SudokuSolver 数独求解器
type SudokuSolver struct {
	rng *rand.Rand
}

// Block 定义移到这里，使其在整个包内可见
type Block struct {
	Rows, Cols [3]int
	Values     [3][3]int
}

// NewSudokuSolver 创建新的求解器
func NewSudokuSolver() *SudokuSolver {
	return &SudokuSolver{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// isSafe 检查在指定位置放置数字是否安全
func (s *SudokuSolver) isSafe(board Board, row, col, num int) bool {
	// 检查行
	for c := 0; c < 9; c++ {
		if board[row][c] == num {
			return false
		}
	}

	// 检查列
	for r := 0; r < 9; r++ {
		if board[r][col] == num {
			return false
		}
	}

	// 检查 3x3 块
	startRow, startCol := 3*(row/3), 3*(col/3)
	for r := startRow; r < startRow+3; r++ {
		for c := startCol; c < startCol+3; c++ {
			if board[r][c] == num {
				return false
			}
		}
	}

	return true
}

// findEmpty 找到下一个空位置
func (s *SudokuSolver) findEmpty(board Board) (row, col int, found bool) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if board[r][c] == 0 {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

// Backtrack 基础回溯算法
func (s *SudokuSolver) Backtrack(board Board) SolverResult {
	startTime := time.Now()

	// 找到空位置
	row, col, found := s.findEmpty(board)
	if !found {
		return SolverResult{
			Solved:    true,
			Board:     board,
			Time:      time.Since(startTime).Seconds(),
			Algorithm: "backtrack",
		}
	}

	// 随机打乱数字顺序
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	s.rng.Shuffle(len(numbers), func(i, j int) {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	})

	// 尝试每个数字
	for _, num := range numbers {
		if s.isSafe(board, row, col, num) {
			board[row][col] = num

			result := s.Backtrack(board)
			if result.Solved {
				return result
			}

			board[row][col] = 0
		}
	}

	return SolverResult{
		Solved:    false,
		Board:     board,
		Time:      time.Since(startTime).Seconds(),
		Algorithm: "backtrack",
	}
}

// PropagateConstraints 约束传播优化
func (s *SudokuSolver) PropagateConstraints(board Board) SolverResult {
	startTime := time.Now()
	s.propagate(&board)
	if s.hasEmpty(board) {
		result := s.Backtrack(board)
		result.Algorithm = "propagate+backtrack"
		result.Time = time.Since(startTime).Seconds()
		return result
	}
	return SolverResult{
		Solved:    true,
		Board:     board,
		Time:      time.Since(startTime).Seconds(),
		Algorithm: "propagate",
	}
}

// propagate 单次约束传播
func (s *SudokuSolver) propagate(board *Board) {
	changed := true
	for changed {
		changed = false
		for r := 0; r < 9; r++ {
			for c := 0; c < 9; c++ {
				if (*board)[r][c] == 0 {
					candidates := s.getCandidates(*board, r, c)
					if len(candidates) == 1 {
						(*board)[r][c] = candidates[0]
						changed = true
					}
				}
			}
		}
	}
}

// getCandidates 获取格子的候选值
func (s *SudokuSolver) getCandidates(board Board, row, col int) []int {
	var candidates []int
	for num := 1; num <= 9; num++ {
		if s.isSafe(board, row, col, num) {
			candidates = append(candidates, num)
		}
	}
	return candidates
}

// hasEmpty 检查是否有空位置
func (s *SudokuSolver) hasEmpty(board Board) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if board[r][c] == 0 {
				return true
			}
		}
	}
	return false
}

// SimulatedAnnealing 模拟退火算法
func (s *SudokuSolver) SimulatedAnnealing(board Board) SolverResult {
	startTime := time.Now()

	// 创建副本
	current := board

	// 随机填充空格
	s.randomFill(&current)

	// 计算初始代价
	initialCost := s.calculateCost(current)

	// 模拟退火参数
	temp := 10000.0
	alpha := 0.995
	minTemp := 0.01

	for temp > minTemp {
		// 生成邻居
		neighbor := current
		s.neighbor(&neighbor)

		newCost := s.calculateCost(neighbor)
		delta := newCost - initialCost

		// 接受或拒绝
		if delta < 0 || s.rng.Float64() < s.exp(-float64(delta)/temp) {
			current = neighbor
			initialCost = newCost
		}

		temp *= alpha
	}

	return SolverResult{
		Solved:    s.calculateCost(current) == 0,
		Board:     current,
		Time:      time.Since(startTime).Seconds(),
		Algorithm: "simulated_annealing",
	}
}

// neighbor 生成邻居状态
func (s *SudokuSolver) neighbor(board *Board) {
	// 随机选择两个空格并交换它们的值
	for {
		r1, c1 := s.rng.Intn(9), s.rng.Intn(9)
		r2, c2 := s.rng.Intn(9), s.rng.Intn(9)

		if board[r1][c1] != 0 && board[r2][c2] != 0 {
			board[r1][c1], board[r2][c2] = board[r2][c2], board[r1][c1]
			break
		}
	}
}

// calculateCost 计算代价函数（违反约束的数量）
func (s *SudokuSolver) calculateCost(board Board) int {
	cost := 0

	// 检查行
	for r := 0; r < 9; r++ {
		counts := make(map[int]int)
		for c := 0; c < 9; c++ {
			if board[r][c] != 0 {
				counts[board[r][c]]++
			}
		}
		for _, count := range counts {
			if count > 1 {
				cost += count - 1
			}
		}
	}

	// 检查列
	for c := 0; c < 9; c++ {
		counts := make(map[int]int)
		for r := 0; r < 9; r++ {
			if board[r][c] != 0 {
				counts[board[r][c]]++
			}
		}
		for _, count := range counts {
			if count > 1 {
				cost += count - 1
			}
		}
	}

	return cost
}

// exp 指数函数
func (s *SudokuSolver) exp(x float64) float64 {
	result := 1.0
	for i := 0; i < 20; i++ {
		result *= 1 + x/float64(i+1)
	}
	return result
}

// randomFill 随机填充空格
func (s *SudokuSolver) randomFill(board *Board) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if board[r][c] == 0 {
				board[r][c] = s.rng.Intn(9) + 1
			}
		}
	}
}

// DivideAndConquer 分而治之算法
func (s *SudokuSolver) DivideAndConquer(board Board) SolverResult {
	startTime := time.Now()

	// 将数独分为 9 个 3x3 块

	var blocks [9]Block
	for i := 0; i < 9; i++ {
		br, bc := i/3, i%3
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				blocks[i].Rows[r] = br*3 + r
				blocks[i].Cols[c] = bc*3 + c
				blocks[i].Values[r][c] = board[br*3+r][bc*3+c]
			}
		}
	}

	// 对每个块求解
	for i := 0; i < 9; i++ {
		block := blocks[i]
		solvedBlock := s.solveBlock(block)

		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				board[block.Rows[r]][block.Cols[c]] = solvedBlock.Values[r][c]
			}
		}
	}

	// 检查是否完成
	if !s.hasEmpty(board) {
		return SolverResult{
			Solved:    true,
			Board:     board,
			Time:      time.Since(startTime).Seconds(),
			Algorithm: "divide_and_conquer",
		}
	}

	// 如果还有空格，使用回溯
	result := s.Backtrack(board)
	result.Algorithm = "divide_and_conquer+backtrack"
	result.Time = time.Since(startTime).Seconds()
	return result
}

// solveBlock 求解单个 3x3 块
func (s *SudokuSolver) solveBlock(block Block) Block {
	empty := make([][2]int, 0, 9)
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if block.Values[r][c] == 0 {
				empty = append(empty, [2]int{r, c})
			}
		}
	}
	s.solveBlockRecursive(&block, empty, 0)
	return block
}

// solveBlockRecursive 块求解递归
func (s *SudokuSolver) solveBlockRecursive(block *Block, empty [][2]int, index int) bool {
	if index >= len(empty) {
		return true
	}

	r, c := empty[index][0], empty[index][1]

	for num := 1; num <= 9; num++ {
		if s.isBlockSafe(block, r, c, num) {
			block.Values[r][c] = num

			if s.solveBlockRecursive(block, empty, index+1) {
				return true
			}

			block.Values[r][c] = 0
		}
	}

	return false
}

// isBlockSafe 检查块内是否安全
func (s *SudokuSolver) isBlockSafe(block *Block, row, col, num int) bool {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if r != row || c != col {
				if block.Values[r][c] == num {
					return false
				}
			}
		}
	}
	return true
}

// GenerateBoard 生成数独游戏
func GenerateBoard(difficulty int) Board {
	// 难度：0=简单，1=中等，2=困难，3=专家
	var emptyCount int
	switch difficulty {
	case 0:
		emptyCount = 30 // 简单：保留 51 个数字
	case 1:
		emptyCount = 45 // 中等：保留 36 个数字
	case 2:
		emptyCount = 55 // 困难：保留 26 个数字
	default:
		emptyCount = 65 // 专家：保留 16 个数字
	}

	// 先生成一个完整的有效数独
	board := generateFullBoard()

	// 移除数字
	removed := 0
	for removed < emptyCount {
		r, c := rand.Intn(9), rand.Intn(9)
		if board[r][c] != 0 {
			board[r][c] = 0
			removed++
		}
	}

	return board
}

// fillBlock 填充 3x3 块
func fillBlock(board *Board, startRow, startCol int) {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}

	for i := 0; i < 9; i++ {
		// 随机选择一个数字
		idx := rand.Intn(len(numbers))
		num := numbers[idx]

		// 从列表中移除
		numbers = append(numbers[:idx], numbers[idx+1:]...)

		// 放置数字
		board[startRow+i/3][startCol+i%3] = num
	}
}

// solveBoard 使用回溯求解数独
func solveBoard(board *Board) bool {
	row, col, found := findEmpty(*board)
	if !found {
		return true
	}

	for num := 1; num <= 9; num++ {
		if isSafe(*board, row, col, num) {
			board[row][col] = num

			if solveBoard(board) {
				return true
			}

			board[row][col] = 0
		}
	}

	return false
}

// findEmpty 找到空位置（全局版本）
func findEmpty(board Board) (row, col int, found bool) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if board[r][c] == 0 {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

// isSafe 检查是否安全（全局版本）
func isSafe(board Board, row, col, num int) bool {
	// 检查行
	for c := 0; c < 9; c++ {
		if board[row][c] == num {
			return false
		}
	}

	// 检查列
	for r := 0; r < 9; r++ {
		if board[r][col] == num {
			return false
		}
	}

	// 检查块
	startRow, startCol := 3*(row/3), 3*(col/3)
	for r := startRow; r < startRow+3; r++ {
		for c := startCol; c < startCol+3; c++ {
			if board[r][c] == num {
				return false
			}
		}
	}

	return true
}

// Solve 主求解入口
func Solve(board Board, algorithm string) SolverResult {
	solver := NewSudokuSolver()

	switch algorithm {
	case "backtrack":
		return solver.Backtrack(board)
	case "propagate":
		return solver.PropagateConstraints(board)
	case "simulated_annealing":
		return solver.SimulatedAnnealing(board)
	case "divide_and_conquer":
		return solver.DivideAndConquer(board)
	default:
		return solver.Backtrack(board)
	}
}

// BoardToString 将棋盘转换为字符串
func BoardToString(board Board) string {
	result := "["
	for r := 0; r < 9; r++ {
		result += "["
		for c := 0; c < 9; c++ {
			if c > 0 {
				result += ","
			}
			result += fmt.Sprintf("%d", board[r][c])
		}
		result += "]"
		if r < 8 {
			result += ","
		}
	}
	result += "]"
	return result
}

// StringToBoard 将字符串转换为棋盘
func StringToBoard(s string) (Board, error) {
	var board Board
	if err := json.Unmarshal([]byte(s), &board); err != nil {
		return board, err
	}
	return board, nil
}

// 修复全局 solveBoard 方法命名冲突，将内部递归求解的函数改名为 solveBoardBacktrack
func solveBoardBacktrack(board *Board) bool {
	row, col, found := findEmpty(*board)
	if !found {
		return true
	}
	for num := 1; num <= 9; num++ {
		if isSafeGlobal(*board, row, col, num) {
			board[row][col] = num
			if solveBoardBacktrack(board) {
				return true
			}
			board[row][col] = 0
		}
	}
	return false
}

// 统一全局 isSafe 命名为 isSafeGlobal
func isSafeGlobal(board Board, row, col, num int) bool {
	// 检查行
	for c := 0; c < 9; c++ {
		if board[row][c] == num {
			return false
		}
	}
	// 检查列
	for r := 0; r < 9; r++ {
		if board[r][col] == num {
			return false
		}
	}
	// 检查块
	startRow, startCol := 3*(row/3), 3*(col/3)
	for r := startRow; r < startRow+3; r++ {
		for c := startCol; c < startCol+3; c++ {
			if board[r][c] == num {
				return false
			}
		}
	}
	return true
}

// 对应修改 generateFullBoard
func generateFullBoard() Board {
	board := Board{}
	for i := 0; i < 9; i += 3 {
		fillBlock(&board, i, i)
	}
	solveBoardBacktrack(&board)
	return board
}

// 修改 IsBoardValid 对应方法名
func IsBoardValid(board Board) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if board[r][c] != 0 {
				val := board[r][c]
				board[r][c] = 0
				if !isSafeGlobal(board, r, c, val) {
					board[r][c] = val
					return false
				}
				board[r][c] = val
			}
		}
	}
	return true
}

// 示例：将 board 转为 JS 对象/数组
func boardToJsValue(board Board) interface{} {
	slice := make([]interface{}, 9)
	for r := 0; r < 9; r++ {
		row := make([]interface{}, 9)
		for c := 0; c < 9; c++ {
			row[c] = board[r][c]
		}
		slice[r] = row
	}
	return slice
}

// 1. 包装 solveBoard
func jsSolveBoard(this js.Value, args []js.Value) interface{} {
	boardJson := args[0].String()
	algorithm := args[1].String()
	board, err := StringToBoard(boardJson)
	if err != nil {
		return `{"solved":false, "algorithm":"error"}`
	}
	result := Solve(board, algorithm)
	resultBytes, _ := json.Marshal(result)
	return string(resultBytes)
}

// 2. 包装 GenerateBoard
func jsGenerateBoard(this js.Value, args []js.Value) interface{} {
	difficulty := args[0].Int()
	board := GenerateBoard(difficulty)

	bytes, _ := json.Marshal(board)
	return string(bytes)
}

// 3. 包装 IsBoardValid
func jsIsBoardValid(this js.Value, args []js.Value) interface{} {
	boardJson := args[0].String()
	board, err := StringToBoard(boardJson)
	if err != nil {
		return false
	}
	return IsBoardValid(board)
}

func main() {
	js.Global().Get("console").Call("log", "Go main() started")
	js.Global().Set("solveBoard", js.FuncOf(jsSolveBoard))
	js.Global().Get("console").Call("log", "solveBoard registered")
	js.Global().Set("generateBoard", js.FuncOf(jsGenerateBoard))
	js.Global().Get("console").Call("log", "generateBoard registered")
	js.Global().Set("isBoardValid", js.FuncOf(jsIsBoardValid))
	js.Global().Get("console").Call("log", "isBoardValid registered")
	readyFunc := js.Global().Get("onWasmReady")
	js.Global().Get("console").Call("log", "onWasmReady type =", readyFunc.Type().String())
	if readyFunc.Type() == js.TypeFunction {
		js.Global().Get("console").Call("log", "calling onWasmReady()")
		readyFunc.Invoke()
		js.Global().Get("console").Call("log", "onWasmReady() invoked")
	} else {
		js.Global().Get("console").Call("log", "onWasmReady is not a function")
	}
	js.Global().Get("console").Call("log", "Go main() entering block")
	<-make(chan struct{})
}
