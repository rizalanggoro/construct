package project

type CreateReq struct {
	Name                 string  `json:"name"`
	Section              string  `json:"section"`
	Plant                string  `json:"plant"`
	ImplementationPlan   *string `json:"implementation_plan,omitempty"`
	Budget               string  `json:"budget"`
	Note                 string  `json:"note"`
	ProgressPPT          bool    `json:"progress_ppt,omitempty"`
	ProgressDrawing      bool    `json:"progress_drawing,omitempty"`
	ProgressRAB          bool    `json:"progress_rab,omitempty"`
	ProgressVendor       bool    `json:"progress_vendor,omitempty"`
	ProgressSPB          bool    `json:"progress_spb,omitempty"`
	ProgressPR           bool    `json:"progress_pr,omitempty"`
	ProgressRINGI        bool    `json:"progress_ringi,omitempty"`
	ProgressPO           bool    `json:"progress_po,omitempty"`
	ProgressConstruction bool    `json:"progress_construction,omitempty"`
	ProgressBAST         bool    `json:"progress_bast,omitempty"`
}

type UpdateReq struct {
	Name                 *string `json:"name,omitempty"`
	Section              *string `json:"section,omitempty"`
	Plant                *string `json:"plant,omitempty"`
	ImplementationPlan   *string `json:"implementation_plan,omitempty"`
	Budget               *string `json:"budget,omitempty"`
	Note                 *string `json:"note,omitempty"`
	Status               *string `json:"status,omitempty"`
	ProgressPPT          *bool   `json:"progress_ppt,omitempty"`
	ProgressDrawing      *bool   `json:"progress_drawing,omitempty"`
	ProgressRAB          *bool   `json:"progress_rab,omitempty"`
	ProgressVendor       *bool   `json:"progress_vendor,omitempty"`
	ProgressSPB          *bool   `json:"progress_spb,omitempty"`
	ProgressPR           *bool   `json:"progress_pr,omitempty"`
	ProgressRINGI        *bool   `json:"progress_ringi,omitempty"`
	ProgressPO           *bool   `json:"progress_po,omitempty"`
	ProgressConstruction *bool   `json:"progress_construction,omitempty"`
	ProgressBAST         *bool   `json:"progress_bast,omitempty"`
}
