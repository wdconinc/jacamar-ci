package slurm

type sacctJobsDetails struct {
	Jobs []sacctJob `json:"jobs"`
}

type sacctJob struct {
	JobID           int                  `json:"job_id"`
	Name            string               `json:"name"`
	DerivedExitCode sacctDerivedExitCode `json:"derived_exit_code"`
	State           sacctState           `json:"state"`
}

type sacctDerivedExitCode struct {
	Status     []string `json:"status"`
	ReturnCode intNoVal `json:"return_code"`
}

type sacctState struct {
	Current []string `json:"current"`
}

type intNoVal struct {
	Set      bool `json:"set"`
	Infinite bool `json:"infinite"`
	Number   int  `json:"number"`
}
