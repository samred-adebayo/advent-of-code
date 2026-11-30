package main

import (
	"aoc/util"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	input, _ := util.ReadMultiLinesFile()

	getTotalSafeReportCount(input)
}

func isReportSafe(reportNum []int) bool {
	flagIncrease, flagDecrease := false, false

	for i := 1; i < len(reportNum); i++ {
		diff := reportNum[i] - reportNum[i-1]

		if diff > 0 {
			flagIncrease = true
		} else if diff < 0 {
			flagDecrease = true
		} else {
			return false
		}

		if flagDecrease && flagIncrease {
			return false
		}

		if diff > 3 || diff < -3 {
			return false
		}
	}

	return true
}

func checkReportSafetyWithDeletion(reportNum []int) bool {

	for i := 0; i < len(reportNum); i++ {
		isSafe := isReportSafeWithDeletion(reportNum, i)
		if isSafe {
			return true
		}
	}

	return false
}

func isReportSafeWithDeletion(report []int, deleteIndex int) bool {
	copyReport := make([]int, len(report))
	copy(copyReport, report)

	if deleteIndex == len(copyReport)-1 {
		copyReport = copyReport[:deleteIndex]
	} else {
		copyReport = append(copyReport[:deleteIndex], copyReport[deleteIndex+1:]...)
	}
	return isReportSafe(copyReport)
}

func getTotalSafeReportCount(reports []string) int {
	var count int
	var countWithDeletion int
	for _, report := range reports {
		reportNum := convertReportStringToIntSlice(report)

		if isReportSafe(reportNum) {
			count++
		} else if checkReportSafetyWithDeletion(reportNum) {
			countWithDeletion++
		}
	}
	fmt.Printf("answer for part 1: %d\nanswer for part 2: %d\n", count, count+countWithDeletion)
	return count
}

// package main

// import (
// 	"aoc/util"
// 	"fmt"
// 	"math"
// 	"strconv"
// 	"strings"
// )

// // helper
func convertReportStringToIntSlice(reportLine string) []int {
	report := make([]int, 0)
	for _, reportString := range strings.Fields(reportLine) {
		reportNumber, _ := strconv.Atoi(reportString)
		report = append(report, reportNumber)
	}
	return report
}

// func main() {
// 	input, _ := util.ReadMultiLinesFile()
// 	var safeReportsCount int
// 	// var unSafeReportsCount int

// 	for _, reportLine := range input {
// 		report := convertReportStringToIntSlice(reportLine)
// 		isReportSafe, unsafeLevels := checkIfReportIsSafe(report)
// 		if isReportSafe {
// 			safeReportsCount += 1
// 			continue
// 		}

// 		// fmt.Println(unsafeLevels, "unsafeLevels")
// 		for _, unsafeLevel := range unsafeLevels {
// 			toleratedReport := make([]int, 0)
// 			hasToleratedReport := false
// 			for _, reportItem := range report {
// 				if reportItem == unsafeLevel && !hasToleratedReport {
// 					hasToleratedReport = true
// 					continue
// 				} else {
// 					toleratedReport = append(toleratedReport, reportItem)
// 				}
// 			}

// 			safe, _ := checkIfReportIsSafe(toleratedReport)

// 			if safe {
// 				safeReportsCount += 1
// 				break
// 			}
// 		}
// 	}

// 	fmt.Println(safeReportsCount)
// 	// fmt.Println(unSafeReportsCount)
// }

// func checkIfReportIsSafe(report []int) (bool, []int) {
// 	hasPositiveDiff := false
// 	hasNegativeDiff := false

// 	for idx := 1; idx < len(report); idx++ {
// 		reportItem := report[idx]
// 		previousReportItem := report[idx-1]
// 		diff := reportItem - previousReportItem

// 		if diff == 0 {
// 			return false, []int{previousReportItem, reportItem}
// 		}

// 		if math.Abs(float64(diff)) > float64(3) {
// 			return false, []int{previousReportItem, reportItem}
// 		}

// 		if diff > 0 {
// 			if hasNegativeDiff {
// 				return false, []int{report[idx-2], previousReportItem, reportItem}
// 			}
// 			hasPositiveDiff = true
// 		}
// 		if diff < 0 {
// 			if hasPositiveDiff {
// 				return false, []int{report[idx-2], previousReportItem, reportItem}
// 			}
// 			hasNegativeDiff = true
// 		}
// 	}

// 	return true, []int{}
// }
