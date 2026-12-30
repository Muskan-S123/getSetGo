package main
import "fmt"
/*type Employee struct{
	name string
	age int
	salary int
}
func displayEmployee(e Employee){
	fmt.Println(e.name)
    fmt.Println(e.age)
    fmt.Println(e.salary)
}
func main(){
	e1:=Employee{
		name:"Muskan",
		age:20,
		salary:560945,
	}
	e2:=Employee{
		name:"sds",
		age:20,
		salary:260945,
	}
	
	fmt.Println(e2)
	e1.age=23
	fmt.Println(e1.age)

}*/
//struct compsition
type Employee struct{
	name string
	age int
	salary int
	address Address
}
type Address struct {
    city string
    state string
	
}
func main(){
	e1:=Employee{
		name: "Muskan",
		age:  20,
		salary:213123,
		address:Address{
			city:"surat",
            state:"guj",

		},
		
	}
	fmt.Println("Employee Name:", e1.name)
	fmt.Println("Employee Age:", e1.age)
	fmt.Println("Employee city:", e1.address.city)
	
}