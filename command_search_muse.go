package main

import (
	"errors"
	"fmt"
	"net/url"
)

func commandSearchMuse(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("no search filters provided")
	}
	var cFlag int
	var lFlag int
	var pFlag int

	for index, val := range args {
		if val == "-c" {
			cFlag = index
		}
		if val == "-l" {
			lFlag = index
		}
		if val == "-p" {
			pFlag = index
		}
	}

	var categorySlice []string
	var locationSlice []string
	var pageNum string
	if cFlag >= 0 {
		categorySlice = args[(cFlag + 1):lFlag]
	}
	if lFlag > 0 {
		locationSlice = args[(lFlag + 1):pFlag]
	}
	if pFlag > 0 {
		pageNum = args[(pFlag + 1)]
	}

	categoryName := url.QueryEscape(makeStrings(categorySlice))
	location := url.QueryEscape(makeStrings(locationSlice))

	jobData, err := cfg.museapi.GetJobsByCategoryAndLocation(categoryName, location, pageNum)
	if err != nil {
		return err
	}

	fmt.Printf("Jobs Matching: Category-%s, Location-%s, and Page Number-%s\n", categoryName, location, pageNum)
	fmt.Println("--------------------------------------------------------------")
	fmt.Println("GENERAL REPORTING ON YOUR SEARCH")
	fmt.Println("--------------------------------")
	fmt.Printf("Number of pages: %v\n", jobData.PageCount)
	fmt.Printf("Items per page: %v\n", jobData.ItemsPerPage)
	fmt.Println("---------------------")
	for _, result := range jobData.Results {
		fmt.Printf("Job Name: %s\n", result.Name)
		fmt.Printf("Tags: %s\n", result.Tags)
		fmt.Printf("Type: %s\n", result.Type)
	}

	return nil
}

// IMPLEMENT
func makeStrings(sliceofstrings []string) string {
	var fullString string
	for i, value := range sliceofstrings {
		if i == len(sliceofstrings) {
			fullString += value
		}
		fullString = fullString + value + " "
	}
	return fullString
}
