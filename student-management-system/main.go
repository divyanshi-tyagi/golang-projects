package main

import "fmt"

// Student structure
type Student struct {
	ID   int
	Name string
	Age  int
}

// Slice to store students
var students []Student

// Add Student
func addStudent() {
	var s Student

	fmt.Print("Enter ID: ")
	fmt.Scan(&s.ID)

	fmt.Print("Enter Name: ")
	fmt.Scan(&s.Name)

	fmt.Print("Enter Age: ")
	fmt.Scan(&s.Age)

	students = append(students, s)

	fmt.Println("✅ Student Added Successfully!")
}

// View Students
func viewStudents() {

	if len(students) == 0 {
		fmt.Println("❌ No Students Found")
		return
	}

	fmt.Println("\n----- Student List -----")

	for _, s := range students {
		fmt.Println("ID:", s.ID)
		fmt.Println("Name:", s.Name)
		fmt.Println("Age:", s.Age)
		fmt.Println("----------------------")
	}
}

// Search Student
func searchStudent() {

	var id int

	fmt.Print("Enter Student ID: ")
	fmt.Scan(&id)

	for _, s := range students {

		if s.ID == id {
			fmt.Println("✅ Student Found")
			fmt.Println("ID:", s.ID)
			fmt.Println("Name:", s.Name)
			fmt.Println("Age:", s.Age)
			return
		}
	}

	fmt.Println("❌ Student Not Found")
}

// Delete Student
func deleteStudent() {

	var id int

	fmt.Print("Enter Student ID: ")
	fmt.Scan(&id)

	for i, s := range students {

		if s.ID == id {

			students = append(students[:i], students[i+1:]...)

			fmt.Println("✅ Student Deleted Successfully!")
			return
		}
	}

	fmt.Println("❌ Student Not Found")
}

// Main Function
func main() {

	for {

		var choice int

		fmt.Println("\n===== STUDENT MANAGEMENT SYSTEM =====")
		fmt.Println("1. Add Student")
		fmt.Println("2. View Students")
		fmt.Println("3. Search Student")
		fmt.Println("4. Delete Student")
		fmt.Println("5. Exit")

		fmt.Print("Enter Choice: ")
		fmt.Scan(&choice)

		switch choice {

		case 1:
			addStudent()

		case 2:
			viewStudents()

		case 3:
			searchStudent()

		case 4:
			deleteStudent()

		case 5:
			fmt.Println("👋 Thank You for Using Student Management System!")
			return

		default:
			fmt.Println("❌ Invalid Choice")
		}
	}
}