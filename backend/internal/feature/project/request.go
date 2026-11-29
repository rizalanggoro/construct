package project

type CreateReq struct {
	Name                 string  `json:"name"`
	Section              string  `json:"section"`
	Plant                string  `json:"plant"`
	ImplementationPlan   *string `json:"implementation_plan,omitempty"`
	Budget               string  `json:"budget"`
	Note                 string  `json:"note"`
	ProgressPPT          string  `json:"progress_ppt,omitempty"`
	ProgressDrawing      string  `json:"progress_drawing,omitempty"`
	ProgressRAB          string  `json:"progress_rab,omitempty"`
	ProgressVendor       string  `json:"progress_vendor,omitempty"`
	ProgressSPB          string  `json:"progress_spb,omitempty"`
	ProgressPR           string  `json:"progress_pr,omitempty"`
	ProgressRINGI        string  `json:"progress_ringi,omitempty"`
	ProgressPO           string  `json:"progress_po,omitempty"`
	ProgressConstruction string  `json:"progress_construction,omitempty"`
	ProgressBAST         string  `json:"progress_bast,omitempty"`
}

type UpdateReq struct {
	Name                 *string `json:"name,omitempty"`
	Section              *string `json:"section,omitempty"`
	Plant                *string `json:"plant,omitempty"`
	ImplementationPlan   *string `json:"implementation_plan,omitempty"`
	Budget               *string `json:"budget,omitempty"`
	Note                 *string `json:"note,omitempty"`
	Status               *string `json:"status,omitempty"`
	ProgressPPT          *string `json:"progress_ppt,omitempty"`
	ProgressDrawing      *string `json:"progress_drawing,omitempty"`
	ProgressRAB          *string `json:"progress_rab,omitempty"`
	ProgressVendor       *string `json:"progress_vendor,omitempty"`
	ProgressSPB          *string `json:"progress_spb,omitempty"`
	ProgressPR           *string `json:"progress_pr,omitempty"`
	ProgressRINGI        *string `json:"progress_ringi,omitempty"`
	ProgressPO           *string `json:"progress_po,omitempty"`
	ProgressConstruction *string `json:"progress_construction,omitempty"`
	ProgressBAST         *string `json:"progress_bast,omitempty"`
}
