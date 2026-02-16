package domain

type ContractStatus uint32

var (
	ContractStatusUnspecified ContractStatus = 0
	ContractStatusActive      ContractStatus = 1
	ContractStatusDisabled    ContractStatus = 2
)

type Contract struct {
	Address          string
	Name             string
	Description      string
	ContractPropData ContractPropData
	ChainID          uint32
	Status           ContractStatus
}

type ContractPropData struct {
	HasTask        bool `json:"has_task"`
	HasBooster     bool `json:"has_booster"`
	HasGuild       bool `json:"has_guild"`
	HasAchievement bool `json:"has_achievement"`
}
