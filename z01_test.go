package z01_test

// code originally written by 01-edu

import "github.com/rezzcode/z01"

func ExamplePrintRune() {
	z01.PrintRune('0')
	z01.PrintRune('1')
	z01.PrintRune('\n')
	z01.PrintRune('♥')
	invalidRune := rune(-1)
	err := z01.PrintRune(invalidRune)
	if err == nil {
		panic("z01.PrintRune should fail with an invalid rune")
	}
	// Output:
	// 01
	// ♥
}
