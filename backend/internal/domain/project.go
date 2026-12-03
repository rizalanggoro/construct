package domain

import "time"

type ProjectStatus string

const (
	ProjectStatusPlanning  ProjectStatus = "planning"
	ProjectStatusOnGoing   ProjectStatus = "on_going"
	ProjectStatusCompleted ProjectStatus = "completed"
	ProjectStatusCancelled ProjectStatus = "cancelled"
)

type Project struct {
	ID                   uint          `json:"id"`
	WorkspaceID          uint          `json:"workspace_id"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
	Name                 string        `json:"name"`
	Section              string        `json:"section"`
	Plant                string        `json:"plant"`
	ImplementationPlan   *time.Time    `json:"implementation_plan"`
	Budget               int64         `json:"budget"`
	Note                 string        `json:"note"`
	Status               ProjectStatus `json:"status"`
	ProgressPPT          bool          `json:"progress_ppt"`
	ProgressDrawing      bool          `json:"progress_drawing"`
	ProgressRAB          bool          `json:"progress_rab"`
	ProgressVendor       bool          `json:"progress_vendor"`
	ProgressSPB          bool          `json:"progress_spb"`
	ProgressPR           bool          `json:"progress_pr"`
	ProgressRINGI        bool          `json:"progress_ringi"`
	ProgressPO           bool          `json:"progress_po"`
	ProgressConstruction bool          `json:"progress_construction"`
	ProgressBAST         bool          `json:"progress_bast"`

	Schedules []Schedule `json:"schedules,omitempty"`
	RabItems  []RabItem  `json:"rab_items,omitempty"`
}
