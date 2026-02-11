package initializers

import "jwt_practice/models"

func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
}
