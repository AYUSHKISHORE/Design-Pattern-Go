package main

import "fmt"

type Report struct {
	Title   string
	Content string
	Tags    []string
}

//for pointers, slice, map we require deep copy otherwise if we do shallow copy -> changing the 2nd object will change 1st one also

func (r *Report) Clone() *Report {
	tagsCopy := make([]string, len(r.Tags))
	copy(tagsCopy, r.Tags) // Deep copy

	return &Report{
		Title:   r.Title,
		Content: r.Content,
		Tags:    tagsCopy,
	}
}

func main() {
	original := &Report{
		Title:   "Monthly Report",
		Content: "Revenue details...",
		Tags:    []string{"finance", "monthly"},
	}

	cloned := original.Clone()
	cloned.Title = "Copied Report"

	fmt.Println("Original:", *original)
	fmt.Println("Clone   :", *cloned)
}
