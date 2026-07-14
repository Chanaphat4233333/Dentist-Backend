package model

type AccountDetail struct {
	Model
	StudentId   string `gorm:"column:student_id;type:varchar(50)" json:"student_id"`
	TitleTh     string `gorm:"column:title_th;type:varchar(255)" json:"title_th"`
	FirstNameTh string `gorm:"column:first_name;type:varchar(255)" json:"first_name"`
	MiddleName  string `gorm:"column:middle_name;type:varchar(255)" json:"middle_name"`
	LastNameTh  string `gorm:"column:last_name;type:varchar(255)" json:"last_name"`
	Gender      string `gorm:"column:gender;type:enum('0','1', '2')" json:"gender"`
	Email       string `gorm:"column:email;type:varchar(255);index" json:"email"`
	Phone       string `gorm:"column:phone;type:varchar(255);index" json:"phone"`
	Year        int    `gorm:"column:year;type:int" json:"year"`
}
