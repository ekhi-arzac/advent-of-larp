package main

import "testing"

func test(val int, expected int, t *testing.T) {
	if val != expected {
		t.Errorf("Expected %d, found %d\n", expected, val)
	}
}
func TestPartOne_1(t *testing.T) {
	res := partOne("roygbv")
	test(res, 11, t)
}

func TestPartOne_2(t *testing.T) {
	res := partOne("vbgyor")
	test(res, 30, t)
}
func TestPartOne_3(t *testing.T) {
	res := partOne("vvvvvv")
	test(res, 35, t)
}


func TestPartTwo_1(t *testing.T) {
	res := partTwo("vrvbvg")
	test(res, 33, t)
}

func TestPartTwo_2(t *testing.T) {
	res := partTwo("groovyyoyo")
	test(res, 55, t)
}
func TestPartTwo_3(t *testing.T) {
	res := partTwo("roygbvroygbvroygbv")
	test(res, 103, t)

}
