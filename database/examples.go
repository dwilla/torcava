package database

// Example usage functions for the database

// CreateUser creates a new user in the database
func CreateUser(name, email string) (*User, error) {
	user := &User{
		Name:  name,
		Email: email,
	}

	result := DB.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

// GetUserByID retrieves a user by their ID
func GetUserByID(id uint) (*User, error) {
	var user User
	result := DB.First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

// GetUserByEmail retrieves a user by their email
func GetUserByEmail(email string) (*User, error) {
	var user User
	result := DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

// GetAllUsers retrieves all users from the database
func GetAllUsers() ([]User, error) {
	var users []User
	result := DB.Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}

	return users, nil
}

// UpdateUser updates a user in the database
func UpdateUser(user *User) error {
	result := DB.Save(user)
	return result.Error
}

// DeleteUser soft deletes a user from the database
func DeleteUser(id uint) error {
	result := DB.Delete(&User{}, id)
	return result.Error
}
