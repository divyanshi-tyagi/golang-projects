package utils

import "golang.org/x/crypto/bcrypt" //package that provide password hashing,
//,verification and salt generation automatically

/*In cryptography, a salt is just a random piece of data (like a random string of text)
that is added to a password before it gets hashed*/

//HashPassword converts a plain password into a bcrypt hash
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword( //generate a random salt and mix with password
		[]byte(password),
		bcrypt.DefaultCost, //cost controls how epensive hashing is: higher cost- more secure ; lower cost- fast
	)

	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil //return the hash bcoz it is easier to store in database
}

//CheckPassword compares a plain password with the stored hash
func CheckPassword(password, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)
}
