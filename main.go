package main

import (
	"fmt"

	"local.package/main/cal"
)

func main() {
	numSlice := make([]float64, 0, 5)
	opSlice := make([]string, 0, 5)
	var num float64
	var op string
	var sum float64 = 0
	var dame bool = false

	fmt.Printf("これは連続した四則演算するためのプログラムです\n")
	fmt.Printf("数字 ⇒ 演算子 ⇒ 数字 ... の順で入力してください。\n")
	fmt.Printf(" +  -  *  / \n")

	for {
		//数字//
		if _, err := fmt.Scan(&num); err != nil {
			fmt.Printf("正しい入力をしてください\n")
			dame = true
			break
		}
		numSlice = append(numSlice, num)

		//演算子//
		fmt.Scan(&op)
		if op == "+" || op == "-" || op == "*" || op == "/" || op == "=" {
		} else {
			fmt.Printf("正しい値を入力してください\n")
			dame = true
			break
		}
		opSlice = append(opSlice, op)

		//計算へ行く//
		if op == "=" {
			break
		}

	}

	if !dame {
		//計算処理//
		sum = numSlice[0]

		for i := 0; i < len(opSlice); i++ {

			o := opSlice[i]
			if o == "=" {
				break
			}

			next := numSlice[i+1]

			switch o {
			case "+":
				sum = cal.Tsizan(sum, next)
			case "-":
				sum = cal.Hikizan(sum, next)
			case "*":
				sum = cal.Kakezan(sum, next)
			case "/":
				sum = cal.Warizan(sum, next)
			}
		}

		fmt.Println("合計：", sum)
	} else {
		fmt.Println("計算は正常に終了しませんでした。")
	}

}
