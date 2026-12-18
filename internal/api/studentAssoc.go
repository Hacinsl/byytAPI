package api

import "fmt"

// refreshStudentAssoc 通过一次页面重定向拿到学生的 studentAssoc，并写回 Client
func (c *Client) refreshStudentAssoc() error {
	a, err := getLocation(c, byytBase+"/student/for-std/lesson-search", nil, LocationPath, "", byytBase+"/home/")
	if err != nil {
		return fmt.Errorf("Failed to get StudentAssoc: %w", err)
	}
	if *a == "" || *a == "lesson-search" {
		return fmt.Errorf("Failed to get StudentAssoc: unexpected redirect target %q", *a)
	}
	c.setStudentAssoc(*a)
	return nil
}
