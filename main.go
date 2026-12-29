/*package main
import "fmt"
func main(){
	fmt.Println("hello world")
}
*/

package main
import "fmt"
/*func main(){
	var name string="Muskan"  //explicitly declares the type
	age:=20             // lets go decide the data type
	height:=5.1
	isStudent:=true
	age=21   //updated the value

	var address string
	fmt.Print("Enter your address: ")
	fmt.Scan(&address)
	fmt.Println(address)

 
	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(height)
	fmt.Println(isStudent)


} */

func main(){
	var num1, num2 int
	var add int
	fmt.Print("Enter 1st num: ")
	fmt.Scan(&num1)
	fmt.Print("Enter 2nd num: ")
	fmt.Scan(&num2)
	add=num1+num2
	fmt.Println(add)


}

