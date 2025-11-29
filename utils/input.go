package utils

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// GetHumanMove prompts the user for a column selection.
// Returns the zero-based column index.
func GetHumanMove(cols int) (int, error) {
	reader := bufio.NewReader(os.Stdin)
	
	for {
		fmt.Printf("Choose a column (1-%d): ", cols)
		
		text, err := reader.ReadString('\n')
		if err != nil {
			return 0, fmt.Errorf("error reading input: %w", err)
		}
		
		text = strings.TrimSpace(text)
		n, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			continue
		}
		
		if n < 1 || n > cols {
			fmt.Printf("Please choose a column between 1 and %d.\n", cols)
			continue
		}
		
		// Convert from 1-based to 0-based index
		return n - 1, nil
	}
}