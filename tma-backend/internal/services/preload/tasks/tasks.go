package tasks

import (
	"database/sql/driver"
	_ "embed"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/pkg/utils"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
	"fibarium/go-kit/constants"
	"fibarium/go-kit/pkg/network"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

var propData = []byte("{}")

//go:embed prod/hidden.json
var prodHidden []byte

//go:embed prod/tasks.json
var prodTasks []byte

//go:embed prod/personal.json
var prodPersonal []byte

//go:embed prod/referral.json
var prodReferral []byte

//go:embed dev/hidden.json
var devHidden []byte

//go:embed dev/tasks.json
var devTasks []byte

//go:embed dev/personal.json
var devPersonal []byte

//go:embed dev/referral.json
var devReferral []byte

type Task struct {
	ShortInfo      *string              `db:"short_info" json:"short_info,omitempty"`
	ParentTaskType *domain.PropertyType `json:"parent_task_type,omitempty"`
	Description    *string              `db:"description" json:"description,omitempty"`
	Name           string               `db:"name" json:"name"`
	LogoURLs       []string             `db:"logo_urls" json:"logo_urls,omitempty"`
	PropData       jsoniter.RawMessage  `db:"prop_data" json:"prop_data,omitempty"`
	Points         int                  `db:"points" json:"points"`
	Priority       int                  `db:"priority" json:"priority,omitempty"`
	Category       domain.TaskCategory  `db:"category" json:"category,omitempty"`
	Type           domain.PropertyType  `db:"type" json:"type"`
	ExternalID     uuid.UUID            `db:"external_id" json:"-"`
	IsActive       bool                 `db:"is_active" json:"is_active"`
	IsOneTime      bool                 `db:"is_one_time" json:"is_one_time"`
	IsWeb          bool                 `db:"is_web" json:"is_web"`
	IsTMA          bool                 `db:"is_tma" json:"is_tma"`
}

func GetHiddenTasks(environment constants.ServiceEnvironment) ([]Task, error) {
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prodHidden
	} else if environment == constants.ServiceEnvironmentDev {
		data = devHidden
	} else if environment == constants.ServiceEnvironmentLocal {
		data = devHidden
	} else {
		panic("unknown environment")
	}

	var tasks []Task
	err := json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	for i := range tasks {
		tasks[i].ExternalID = utils.NewID()
		tasks[i].Category = domain.TaskCategoryHidden
		if tasks[i].PropData == nil {
			tasks[i].PropData = propData
		}
	}

	return tasks, nil
}

type taskPropDataOnchain struct {
	Address string          `json:"address"`
	ChainID network.ChainID `json:"chain_id"`
}

func GetAllTasks(environment constants.ServiceEnvironment, frensCollection string) ([]Task, error) {
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prodTasks
	} else if environment == constants.ServiceEnvironmentDev {
		data = devTasks
	} else if environment == constants.ServiceEnvironmentLocal {
		data = devTasks
	} else {
		panic("unknown environment")
	}

	var tasks []Task
	err := json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	for i := range tasks {
		tasks[i].ExternalID = utils.NewID()
		tasks[i].Category = domain.TaskCategoryAll
		if tasks[i].PropData == nil {
			tasks[i].PropData = propData
		}
	}

	for i := range tasks {
		if tasks[i].Name == "Fibarium Frens" {
			var taskValue taskPropDataOnchain
			err = json.Unmarshal(tasks[i].PropData, &taskValue)
			if err != nil {
				return nil, err
			}
			taskValue.Address = frensCollection

			tasks[i].PropData, err = json.Marshal(taskValue)
			if err != nil {
				return nil, err
			}
		}
	}

	return tasks, nil
}

func GetPersonalTasks(environment constants.ServiceEnvironment) ([]Task, error) {
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prodPersonal
	} else if environment == constants.ServiceEnvironmentDev {
		data = devPersonal
	} else if environment == constants.ServiceEnvironmentLocal {
		data = devPersonal
	} else {
		panic("unknown environment")
	}

	var tasks []Task
	err := json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	for i := range tasks {
		tasks[i].ExternalID = utils.NewID()
		tasks[i].Category = domain.TaskCategoryTask
		if tasks[i].PropData == nil {
			tasks[i].PropData = propData
		}
	}

	return tasks, nil
}

func GetReferralTasks(environment constants.ServiceEnvironment) ([]Task, error) {
	var data []byte
	if environment == constants.ServiceEnvironmentProd {
		data = prodReferral
	} else if environment == constants.ServiceEnvironmentDev {
		data = devReferral
	} else if environment == constants.ServiceEnvironmentLocal {
		data = devReferral
	} else {
		panic("unknown environment")
	}

	var tasks []Task
	err := json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	for i := range tasks {
		tasks[i].ExternalID = utils.NewID()
		tasks[i].Category = domain.TaskCategoryReferralClaim
		if tasks[i].PropData == nil {
			tasks[i].PropData = propData
		}
	}

	return tasks, nil
}

func (up *Task) Value() (driver.Value, error) {
	return json.Marshal(up)
}

func (up *Task) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(b, &up)
}
