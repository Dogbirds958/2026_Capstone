package main

import (
	"bufio"
	"fmt"
	"os"

	"mycontainer/phi"
)

func main() {

	masker := phi.NewMasker()

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== PHI Mask Test ===")
	fmt.Println("input text")
	fmt.Println()

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		text := scanner.Text()

		if text == "" {
			break
		}

		result := masker.Mask(text)

		fmt.Println()
		fmt.Println("masked")
		fmt.Println(result.MaskedText)

		fmt.Println()
		fmt.Println("entity")

		for _, entity := range result.Entities {
			fmt.Printf(
				"%s (%d ~ %d)\n",
				entity.Type,
				entity.Start,
				entity.End,
			)
		}

		fmt.Println()
	}
}