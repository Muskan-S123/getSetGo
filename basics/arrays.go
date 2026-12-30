package main
import "fmt"
/*func main(){
	marks:=[5] int {20,23,45,54,21}
	for i:=0;i<len(marks);i++{
		fmt.Println(marks[i])
	}

}*/
func main(){
	marks:=[5] int {12,36,25,16,28}
	var total int=0
	var highest int=marks[0]
	for i:=0;i<len(marks);i++{
		if marks[i]>highest{
			highest=marks[i]
		}
	}
	fmt.Println(highest)
	for i:=0;i<len(marks);i++{
		total=total+marks[i]
		
	}
	avg:=float64(total)/5
	fmt.Println(total)
	fmt.Println(avg)

}

//slices
