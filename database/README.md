# Database Package

This package provides database access using GORM ORM with SQLite.

## Files

- `database.go` - Database initialization and configuration
- `models.go` - Data models (User, etc.)
- `examples.go` - Example CRUD functions
- `README.md` - This file

## GORM Quick Reference

### Creating Records

```go
user := User{Name: "John", Email: "john@example.com"}
db.Create(&user) // user.ID will be populated after creation
```

### Querying

```go
// Get by primary key
var user User
db.First(&user, 1) // Find user with ID = 1

// Get by field
db.Where("email = ?", "john@example.com").First(&user)

// Get multiple
var users []User
db.Where("name LIKE ?", "%John%").Find(&users)

// Get all
db.Find(&users)
```

### Updating

```go
// Update single field
db.Model(&user).Update("name", "Jane")

// Update multiple fields (only non-zero values)
db.Model(&user).Updates(User{Name: "Jane", Email: "jane@example.com"})

// Update multiple fields (including zero values)
db.Model(&user).Updates(map[string]interface{}{"name": "Jane", "age": 0})

// Save (updates all fields)
user.Name = "Jane"
db.Save(&user)
```

### Deleting

```go
// Soft delete (sets deleted_at)
db.Delete(&user, 1)

// Permanent delete
db.Unscoped().Delete(&user, 1)

// Delete with conditions
db.Where("age = ?", 20).Delete(&User{})
```

### Advanced Queries

```go
// Count
var count int64
db.Model(&User{}).Where("name = ?", "John").Count(&count)

// Order
db.Order("created_at desc").Find(&users)

// Limit & Offset (pagination)
db.Limit(10).Offset(20).Find(&users)

// Select specific fields
db.Select("name", "email").Find(&users)

// Pluck (get single column as slice)
var emails []string
db.Model(&User{}).Pluck("email", &emails)

// Distinct
db.Distinct("name").Find(&users)
```

### Associations

```go
// Has One / Belongs To
type User struct {
    gorm.Model
    Profile Profile
}
type Profile struct {
    gorm.Model
    UserID uint
}

// Has Many
type User struct {
    gorm.Model
    Posts []Post
}
type Post struct {
    gorm.Model
    UserID uint
}

// Preload associations
db.Preload("Posts").Find(&users)
```

### Transactions

```go
err := db.Transaction(func(tx *gorm.DB) error {
    if err := tx.Create(&user).Error; err != nil {
        return err
    }
    if err := tx.Create(&post).Error; err != nil {
        return err
    }
    return nil
})
```

### Raw SQL

```go
// Raw query
var result []User
db.Raw("SELECT * FROM users WHERE name = ?", "John").Scan(&result)

// Exec
db.Exec("UPDATE users SET name = ? WHERE id = ?", "Jane", 1)
```

## Common GORM Tags

- `gorm:"primarykey"` - Primary key
- `gorm:"unique"` - Unique constraint
- `gorm:"uniqueIndex"` - Create unique index
- `gorm:"index"` - Create index
- `gorm:"not null"` - NOT NULL constraint
- `gorm:"type:varchar(100)"` - Specify column type
- `gorm:"default:true"` - Default value
- `gorm:"column:custom_name"` - Custom column name
- `gorm:"-"` - Ignore field
- `gorm:"embedded"` - Embed struct

## Documentation

Full GORM documentation: https://gorm.io/docs/
