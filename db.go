package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func InitDB(path string) error {
	var err error
	db, err = sql.Open("sqlite3", path)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	if err = db.Ping(); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}
	return createTables()
}

func createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		parent_phone TEXT NOT NULL,
		age INTEGER NOT NULL,
		course TEXT NOT NULL CHECK(course IN ('Scratch','Python','机器人','其他'))
	);
	CREATE TABLE IF NOT EXISTS classes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		course_type TEXT NOT NULL CHECK(course_type IN ('Scratch','Python','机器人','其他')),
		teacher TEXT NOT NULL,
		max_students INTEGER NOT NULL CHECK(max_students > 0),
		schedule TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS class_students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		class_id INTEGER NOT NULL,
		UNIQUE(student_id, class_id),
		FOREIGN KEY(student_id) REFERENCES students(id) ON DELETE CASCADE,
		FOREIGN KEY(class_id) REFERENCES classes(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS checkins (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		class_id INTEGER NOT NULL,
		date TEXT NOT NULL,
		student_id INTEGER NOT NULL,
		UNIQUE(class_id, date, student_id),
		FOREIGN KEY(class_id) REFERENCES classes(id) ON DELETE CASCADE,
		FOREIGN KEY(student_id) REFERENCES students(id) ON DELETE CASCADE
	);
	`
	_, err := db.Exec(schema)
	return err
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

type Student struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ParentPhone string `json:"parent_phone"`
	Age         int    `json:"age"`
	Course      string `json:"course"`
}

func CreateStudent(s *Student) error {
	res, err := db.Exec("INSERT INTO students(name, parent_phone, age, course) VALUES(?,?,?,?)",
		s.Name, s.ParentPhone, s.Age, s.Course)
	if err != nil {
		return err
	}
	s.ID, _ = res.LastInsertId()
	return nil
}

func ListStudents() ([]Student, error) {
	rows, err := db.Query("SELECT id, name, parent_phone, age, course FROM students ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.ParentPhone, &s.Age, &s.Course); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func UpdateStudent(s *Student) error {
	_, err := db.Exec("UPDATE students SET name=?, parent_phone=?, age=?, course=? WHERE id=?",
		s.Name, s.ParentPhone, s.Age, s.Course, s.ID)
	return err
}

func DeleteStudent(id int64) error {
	_, err := db.Exec("DELETE FROM students WHERE id=?", id)
	return err
}

type Class struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CourseType string `json:"course_type"`
	Teacher    string `json:"teacher"`
	MaxStudents int   `json:"max_students"`
	Schedule   string `json:"schedule"`
}

func CreateClass(c *Class) error {
	res, err := db.Exec("INSERT INTO classes(name, course_type, teacher, max_students, schedule) VALUES(?,?,?,?,?)",
		c.Name, c.CourseType, c.Teacher, c.MaxStudents, c.Schedule)
	if err != nil {
		return err
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

func ListClasses() ([]Class, error) {
	rows, err := db.Query("SELECT id, name, course_type, teacher, max_students, schedule FROM classes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Class
	for rows.Next() {
		var c Class
		if err := rows.Scan(&c.ID, &c.Name, &c.CourseType, &c.Teacher, &c.MaxStudents, &c.Schedule); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func GetClass(id int64) (*Class, error) {
	var c Class
	err := db.QueryRow("SELECT id, name, course_type, teacher, max_students, schedule FROM classes WHERE id=?", id).
		Scan(&c.ID, &c.Name, &c.CourseType, &c.Teacher, &c.MaxStudents, &c.Schedule)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateClass(c *Class) error {
	_, err := db.Exec("UPDATE classes SET name=?, course_type=?, teacher=?, max_students=?, schedule=? WHERE id=?",
		c.Name, c.CourseType, c.Teacher, c.MaxStudents, c.Schedule, c.ID)
	return err
}

func DeleteClass(id int64) error {
	_, err := db.Exec("DELETE FROM classes WHERE id=?", id)
	return err
}

func GetClassStudentCount(classID int64) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM class_students WHERE class_id=?", classID).Scan(&count)
	return count, err
}

func AddStudentToClass(studentID, classID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var maxStudents int
	err = tx.QueryRow("SELECT max_students FROM classes WHERE id=?", classID).Scan(&maxStudents)
	if err != nil {
		return fmt.Errorf("班级不存在")
	}

	var count int
	err = tx.QueryRow("SELECT COUNT(*) FROM class_students WHERE class_id=?", classID).Scan(&count)
	if err != nil {
		return err
	}

	if count >= maxStudents {
		return fmt.Errorf("班级人数已满（上限%d人），无法加入", maxStudents)
	}

	_, err = tx.Exec("INSERT INTO class_students(student_id, class_id) VALUES(?,?)", studentID, classID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func RemoveStudentFromClass(studentID, classID int64) error {
	_, err := db.Exec("DELETE FROM class_students WHERE student_id=? AND class_id=?", studentID, classID)
	return err
}

func ListClassStudents(classID int64) ([]Student, error) {
	rows, err := db.Query(`
		SELECT s.id, s.name, s.parent_phone, s.age, s.course
		FROM students s
		JOIN class_students cs ON s.id = cs.student_id
		WHERE cs.class_id = ?
		ORDER BY s.id`, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.ParentPhone, &s.Age, &s.Course); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func ListStudentClasses(studentID int64) ([]Class, error) {
	rows, err := db.Query(`
		SELECT c.id, c.name, c.course_type, c.teacher, c.max_students, c.schedule
		FROM classes c
		JOIN class_students cs ON c.id = cs.class_id
		WHERE cs.student_id = ?
		ORDER BY c.id`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Class
	for rows.Next() {
		var c Class
		if err := rows.Scan(&c.ID, &c.Name, &c.CourseType, &c.Teacher, &c.MaxStudents, &c.Schedule); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

type Checkin struct {
	ID        int64  `json:"id"`
	ClassID   int64  `json:"class_id"`
	Date      string `json:"date"`
	StudentID int64  `json:"student_id"`
}

func CreateCheckin(classID int64, date string, studentID int64) error {
	_, err := db.Exec("INSERT INTO checkins(class_id, date, student_id) VALUES(?,?,?)", classID, date, studentID)
	return err
}

func ListCheckins(classID int64, date string) ([]Student, error) {
	rows, err := db.Query(`
		SELECT s.id, s.name, s.parent_phone, s.age, s.course
		FROM students s
		JOIN checkins ck ON s.id = ck.student_id
		WHERE ck.class_id = ? AND ck.date = ?
		ORDER BY s.id`, classID, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.ParentPhone, &s.Age, &s.Course); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func GetClassTotalSessions(classID int64) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(DISTINCT date) FROM checkins WHERE class_id=?", classID).Scan(&count)
	if count == 0 {
		var csCount int
		err2 := db.QueryRow("SELECT COUNT(*) FROM class_students WHERE class_id=?", classID).Scan(&csCount)
		if err2 != nil {
			return 0, err2
		}
		if csCount > 0 {
			return 0, nil
		}
	}
	return count, err
}

func GetStudentCheckinCount(studentID, classID int64) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM checkins WHERE student_id=? AND class_id=?", studentID, classID).Scan(&count)
	return count, err
}

type MonthlyStat struct {
	ClassID   int64  `json:"class_id"`
	ClassName string `json:"class_name"`
	Checkins  int    `json:"checkins"`
}

func GetMonthlyStats(month string) ([]MonthlyStat, error) {
	rows, err := db.Query(`
		SELECT c.id, c.name, COUNT(ck.id) as checkins
		FROM classes c
		LEFT JOIN checkins ck ON c.id = ck.class_id AND ck.date LIKE ?
		GROUP BY c.id, c.name
		ORDER BY c.id`, month+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []MonthlyStat
	for rows.Next() {
		var s MonthlyStat
		if err := rows.Scan(&s.ClassID, &s.ClassName, &s.Checkins); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func IsStudentInClass(studentID, classID int64) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM class_students WHERE student_id=? AND class_id=?", studentID, classID).Scan(&count)
	return count > 0, err
}

func SeedData() {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM students").Scan(&count)
	if count > 0 {
		return
	}

	os.Stderr.WriteString("正在初始化示例数据...\n")

	students := []Student{
		{Name: "张小明", ParentPhone: "13800001111", Age: 8, Course: "Scratch"},
		{Name: "李思涵", ParentPhone: "13800002222", Age: 10, Course: "Python"},
		{Name: "王浩宇", ParentPhone: "13800003333", Age: 9, Course: "机器人"},
		{Name: "赵雨萱", ParentPhone: "13800004444", Age: 11, Course: "Python"},
		{Name: "刘子轩", ParentPhone: "13800005555", Age: 7, Course: "Scratch"},
	}
	for i := range students {
		CreateStudent(&students[i])
	}

	classes := []Class{
		{Name: "Scratch启蒙A班", CourseType: "Scratch", Teacher: "陈老师", MaxStudents: 8, Schedule: "周六 09:00-10:30"},
		{Name: "Python基础B班", CourseType: "Python", Teacher: "林老师", MaxStudents: 10, Schedule: "周日 14:00-15:30"},
		{Name: "机器人创客C班", CourseType: "机器人", Teacher: "黄老师", MaxStudents: 6, Schedule: "周六 14:00-16:00"},
	}
	for i := range classes {
		CreateClass(&classes[i])
	}

	pairs := [][2]int64{
		{1, 1}, {5, 1},
		{2, 2}, {4, 2},
		{3, 3},
	}
	for _, p := range pairs {
		AddStudentToClass(p[0], p[1])
	}

	checkinData := []struct {
		ClassID   int64
		Date      string
		StudentID int64
	}{
		{1, "2026-06-01", 1},
		{1, "2026-06-01", 5},
		{2, "2026-06-01", 2},
		{2, "2026-06-01", 4},
		{3, "2026-06-01", 3},
	}
	for _, c := range checkinData {
		CreateCheckin(c.ClassID, c.Date, c.StudentID)
	}

	os.Stderr.WriteString("示例数据初始化完成\n")
}
