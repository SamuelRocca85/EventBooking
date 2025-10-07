package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)

	return string(bytes), err

}

func ComparePasswords(hashPasswd string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashPasswd), []byte(password))

	return err == nil
}
