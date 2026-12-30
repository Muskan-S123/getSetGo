package main
import "fmt"
type Employee struct{
	name string
	age int
	salary int
}
func (e Employee) display(){
	fmt.Println("name", e.name)
	fmt.Println("Age:", e.age)
    fmt.Println("Salary:", e.salary)
}
func main(){
	e1:=Employee{
		name:"Muskan",
		age:20,
		salary:21112,
	}
	e1.display()

}