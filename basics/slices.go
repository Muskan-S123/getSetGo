// it can change its size
package main
import "fmt"
func main(){
	marks:=[] int {10, 20, 30, 40, 50}
	//removing an ele=ment
	marks=append(marks[:2], marks[3:]...)
	//make
	marks=make([]int,6,50)
	marks=append(marks,57)
	fmt.Println(marks)
	fmt.Println(marks[2])
	fmt.Println(len(marks))
}