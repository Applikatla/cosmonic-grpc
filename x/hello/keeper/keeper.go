package keeper

import (
	"github.com/Applikatla/minimal_grpc_setup_go/internal/db"
	"gorm.io/gorm"
)

type Keeper struct {
	DB *gorm.DB
}

func NewKeeper(db *gorm.DB) *Keeper {
	return &Keeper{DB: db}
}

func (k *Keeper) SaveHello(msg string) (int64, error) {
	hello := db.Hello{Message: msg}
	if err := k.DB.Create(&hello).Error; err != nil {
		return 0, err
	}
	return hello.Id, nil
}

func (k *Keeper) GetHello(id int64) (*db.Hello, error) {
	hello := db.Hello{}

	if err := k.DB.First(&hello, id).Error; err != nil {
		return nil, err
	}

	return &hello, nil
}
