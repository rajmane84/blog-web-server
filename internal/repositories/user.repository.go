package repositories

import (
	"context"
	"time"

	"github.com/rajmane84/go-blog-web-server/internal/db"
	"github.com/rajmane84/go-blog-web-server/internal/models"

	"go.mongodb.org/mongo-driver/bson"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(user *models.User) error {

	collection := db.DB.Collection("users")

	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	_, err := collection.InsertOne(
		context.Background(),
		user,
	)

	return err
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {

	collection := db.DB.Collection("users")

	var user models.User

	err := collection.FindOne(
		context.Background(),
		bson.M{
			"email": email,
		},
	).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}