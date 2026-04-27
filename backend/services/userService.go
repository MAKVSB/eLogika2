package services

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"unicode"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserServiceI interface {
	GeneratePassword(user *models.User) string
	PasswordCheck(password string, user *models.User) (bool, string)
	HashPassword(password string) (string, error)
	CheckPasswordHash(password, hash string) bool
}

type userService struct {
	userRepo repositories.UserRepositoryI
}

func NewUserService(userRepo repositories.UserRepositoryI) UserServiceI {
	return &userService{userRepo}
}

const (
	passwordLength = 15
	upperLetters   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowerLetters   = "abcdefghijklmnopqrstuvwxyz"
	numbers        = "0123456789"
	specialChars   = "!@#$%^&*()-_=+[]{}|;:'\",.<>?/`~"
	allChars       = upperLetters + lowerLetters + numbers + specialChars
)

func (s userService) GeneratePassword(user *models.User) string {
	for {
		var password strings.Builder
		// Ensure at least one of each required type
		password.WriteByte(upperLetters[randomIndex(len(upperLetters))])
		password.WriteByte(numbers[randomIndex(len(numbers))])
		password.WriteByte(specialChars[randomIndex(len(specialChars))])

		// Fill the rest with random characters
		for password.Len() < passwordLength {
			password.WriteByte(allChars[randomIndex(len(allChars))])
		}

		// Shuffle password to avoid predictable pattern
		pwRunes := []rune(password.String())
		shuffleRunes(pwRunes)
		finalPassword := string(pwRunes)

		// Check if it contains name or surname
		lowerPassword := strings.ToLower(finalPassword)
		if user.FirstName != "" && strings.Contains(lowerPassword, strings.ToLower(user.FirstName)) {
			continue
		}
		if user.FamilyName != "" && strings.Contains(lowerPassword, strings.ToLower(user.FamilyName)) {
			continue
		}

		return finalPassword
	}
}

// randomIndex returns a secure random index from 0 to max-1
func randomIndex(max int) int {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max)))
	return int(n.Int64())
}

// shuffleRunes shuffles a slice of runes in-place
func shuffleRunes(runes []rune) {
	for i := len(runes) - 1; i > 0; i-- {
		j := randomIndex(i + 1)
		runes[i], runes[j] = runes[j], runes[i]
	}
}

func (s userService) PasswordCheck(password string, user *models.User) (bool, string) {
	const minLength = 8
	specialChars := "!@#$%^&*()-_=+[]{}|;:'\",.<>?/`~"

	if len(password) < minLength {
		return false, fmt.Sprintf("Password must be at least %d characters long", minLength)
	}

	var hasNumber, hasUpper, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsNumber(c):
			hasNumber = true
		case unicode.IsUpper(c):
			hasUpper = true
		case strings.ContainsRune(specialChars, c):
			hasSpecial = true
		}
	}

	if !hasNumber {
		return false, "Password must contain at least one number"
	}
	if !hasUpper {
		return false, "Password must contain at least one uppercase letter"
	}
	if !hasSpecial {
		return false, "Password must contain at least one special character"
	}

	lowerPassword := strings.ToLower(password)
	if user.FirstName != "" && strings.Contains(lowerPassword, strings.ToLower(user.FirstName)) {
		return false, "Password cannot contain your name"
	}
	if user.FamilyName != "" && strings.Contains(lowerPassword, strings.ToLower(user.FamilyName)) {
		return false, "Password cannot contain your surname"
	}

	return true, ""
}

func (s userService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func (s userService) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
