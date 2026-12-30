//it is used to store key value pair
package main
import "fmt"
func main(){
	marks:=map[string] int{
		"Muskan":32,
		"kjdas":12,
	}
	for name, mark:=range marks{
		fmt.Println(name,mark)
	}
	
}
