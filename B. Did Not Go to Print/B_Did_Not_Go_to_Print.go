package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var t int
	if _, err := fmt.Fscan(in, &t); err != nil {
		return
	}

	for ; t > 0; t-- {
		var n int
		var comm string
		fmt.Fscan(in, &n, &comm)

		paperSt := make([]int, 0, n)
		printedSet := make(map[int]struct{}, n)

		for i := 0; i < n; i++ {
			switch comm[i] {
			case '1':
				paperSt = append(paperSt, i+1)
			case '2':
				if len(paperSt) > 0 {
					paperSt = paperSt[:len(paperSt)-1]
					printedSet[i+1] = struct{}{}
				}
			}
		}

		for len(paperSt) > 0 {
			top := paperSt[len(paperSt)-1]
			paperSt = paperSt[:len(paperSt)-1]
			printedSet[top] = struct{}{}
		}

		printed := make([]int, 0, len(printedSet))
		for val := range printedSet {
			printed = append(printed, val)
		}
		sort.Ints(printed)

		fmt.Fprintln(out, len(printed))
		for i, val := range printed {
			if i > 0 {
				fmt.Fprint(out, " ")
			}
			fmt.Fprint(out, val)
		}
		fmt.Fprintln(out)
	}
}
