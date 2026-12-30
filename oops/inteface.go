package main
import "fmt"
type Speaker interface{
	speak()
}
type Human struct{
	name string

}
type Dog struct{
	name string
}
func (h Human) speak(){
	fmt.Println(h.name, "says heelo")
}
func (d Dog) bark(){
	fmt.Println(d.name, "barks")
}
func makeSound(s Speaker){
	s.speak()
}
func main(){
	h := Human{name: "Muskan"}
    d := Dog{name: "Bruno"}

    makeSound(h)
    makeSound(d)


}