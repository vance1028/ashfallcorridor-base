package domain

func StatusCounts(clearance_jobs []ClearanceJob) map[ClearanceJobStatus]int {
	counts := make(map[ClearanceJobStatus]int)
	for _, task := range clearance_jobs {
		counts[task.Status]++
	}
	return counts
}
