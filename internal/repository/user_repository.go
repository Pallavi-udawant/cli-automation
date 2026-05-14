package repository

import (
	"go-automation-platform/internal/database"
	"go-automation-platform/internal/models"
)

func CreateUser(user models.User) error {

	query := `
	INSERT INTO users(name, email)
	VALUES($1, $2)
	`

	_, err := database.DB.Exec(
		query,
		user.Name,
		user.Email,
	)

	return err
}

func GetUsers() ([]models.User, error) {

	query := `
	SELECT id, name, email FROM users
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []models.User

	for rows.Next() {

		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}
func GetUserByID(id int) (models.User, error) {

	query := `
	SELECT id, name, email
	FROM users
	WHERE id=$1
	`

	var user models.User

	//QueryRow():Used when fetching single record.
	err := database.DB.QueryRow(
		query,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
	)

	return user, err
}
func UpdateUser(id int, user models.User) error {

	query := `
	UPDATE users
	SET name=$1, email=$2
	WHERE id=$3
	`

	_, err := database.DB.Exec(
		query,
		user.Name,
		user.Email,
		id,
	)

	return err
}
func DeleteUser(id int) error {

	query := `
	DELETE FROM users
	WHERE id=$1
	`

	_, err := database.DB.Exec(
		query,
		id,
	)

	return err
}
