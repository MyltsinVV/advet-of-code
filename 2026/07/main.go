package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Каждая строка — уравнение. Переводим их в систему линейных уравнений
// (отдельно для x и для y) и решаем методом Гаусса.
//
//   A is at 10,20        →  A = 10
//   A is +3,-4 from B    →  A - B = 3
//   A is between B and C →  2A - B - C = 0

type eq struct {
	coef  map[string]float64 // имя → коэффициент
	right [2]float64         // правая часть для x и для y
}

func main() {
	eqs := parse(readInput("data.txt"))

	// все имена → номер столбца
	idx := map[string]int{}
	names := []string{}
	for _, e := range eqs {
		for n := range e.coef {
			if _, ok := idx[n]; !ok {
				idx[n] = len(names)
				names = append(names, n)
			}
		}
	}

	xs := gauss(eqs, idx, 0)
	ys := gauss(eqs, idx, 1)

	fmt.Println("Part 1:", answer(xs, ys, idx, "SHOVEL"))
	fmt.Println("Part 2:", answer(xs, ys, idx, "X"))
}

func readInput(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func parseXY(s string) (float64, float64) {
	nums := strings.Split(s, ",")
	x, _ := strconv.Atoi(nums[0])
	y, _ := strconv.Atoi(nums[1])
	return float64(x), float64(y)
}

func parse(lines []string) []eq {
	eqs := []eq{}
	for _, s := range lines {
		f := strings.Fields(s)
		e := eq{coef: map[string]float64{}}
		switch len(f) {
		case 4: // A = x
			x, y := parseXY(f[3])
			e.coef[f[0]] = 1
			e.right = [2]float64{x, y}
		case 5: // A - B = d
			x, y := parseXY(f[2])
			e.coef[f[0]] += 1
			e.coef[f[4]] -= 1
			e.right = [2]float64{x, y}
		case 6: // 2A - B - C = 0
			e.coef[f[0]] += 2
			e.coef[f[3]] -= 1
			e.coef[f[5]] -= 1
		}
		eqs = append(eqs, e)
	}
	return eqs
}

// gauss решает систему для одной оси (0 — x, 1 — y).
// Возвращает значение для каждого столбца, NaN — если переменная не определена.
func gauss(eqs []eq, idx map[string]int, axis int) []float64 {
	n := len(idx)
	// матрица: строка = уравнение, последний столбец — правая часть
	rows := make([][]float64, len(eqs))
	for i, e := range eqs {
		row := make([]float64, n+1)
		for name, c := range e.coef {
			row[idx[name]] = c
		}
		row[n] = e.right[axis]
		rows[i] = row
	}

	pivotRow := make([]int, n) // в какой строке «главная» единица столбца
	for i := range pivotRow {
		pivotRow[i] = -1
	}

	r := 0
	for col := 0; col < n && r < len(rows); col++ {
		// ищем строку с самым большим по модулю числом в этом столбце
		best := -1
		for i := r; i < len(rows); i++ {
			if math.Abs(rows[i][col]) > 1e-9 && (best == -1 || math.Abs(rows[i][col]) > math.Abs(rows[best][col])) {
				best = i
			}
		}
		if best == -1 {
			continue
		}
		rows[r], rows[best] = rows[best], rows[r]

		// делаем в этой ячейке единицу
		p := rows[r][col]
		for k := col; k <= n; k++ {
			rows[r][k] /= p
		}
		// вычитаем строку из всех остальных, обнуляя столбец
		for i := range rows {
			if i == r || rows[i][col] == 0 {
				continue
			}
			f := rows[i][col]
			for k := col; k <= n; k++ {
				rows[i][k] -= f * rows[r][k]
			}
		}
		pivotRow[col] = r
		r++
	}

	res := make([]float64, n)
	for col := 0; col < n; col++ {
		res[col] = math.NaN()
		pr := pivotRow[col]
		if pr == -1 {
			continue
		}
		// значение определено, только если в строке не осталось других переменных
		free := false
		for k := 0; k < n; k++ {
			if k != col && math.Abs(rows[pr][k]) > 1e-9 {
				free = true
				break
			}
		}
		if !free {
			res[col] = rows[pr][n]
		}
	}
	return res
}

func answer(xs, ys []float64, idx map[string]int, name string) string {
	i, ok := idx[name]
	if !ok || math.IsNaN(xs[i]) || math.IsNaN(ys[i]) {
		return "не найдено"
	}
	return fmt.Sprintf("%d,%d", int(math.Round(xs[i])), int(math.Round(ys[i])))
}