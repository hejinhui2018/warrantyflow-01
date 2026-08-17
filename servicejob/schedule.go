package servicejob

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"sort"
)

func SortByStart(jobs []domain.ServiceJob) {
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].StartedAt.Before(jobs[j].StartedAt) })
}
