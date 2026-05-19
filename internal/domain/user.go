package domain


type User struct {
	ID int
	FirstName string
	LastName string
}


func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

func (u *User) Rename(firstName, lastName string) {
	u.FirstName = firstName
	u.LastName = lastName
}
