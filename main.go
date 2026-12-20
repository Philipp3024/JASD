package main
import(
"fmt"
"os"
"log"
"strconv"
)

var limit int = 32767 // Object Limit, you are free to change it but it is not recommended
var cli bool = true //Turn the cli on and off to implement this as an Import.
var opt int 
var newname string
var edit int
var del string
var currentfiles int
var number int 

func main(){
 if cli == true{
 fmt.Println("Would you like to: 1. Create an Object 2. Edit an Object 3. Delete an Object")
 fmt.Println(":")
 fmt.Scan(&opt)

  switch(opt){

  case 1: 
  fmt.Println("Name:")
  fmt.Scan(&newname)
  add()
  case 2:
  fmt.Println("Enter the Object:")
  fmt.Scan(&edit)
  case 3:
  fmt.Println("Enter the Object:")
  fmt.Scan(&del)
  delob()
  }
 }else {
 fmt.Println("In Progress.")
	
}

}



func mng(){
 //This Function Manages the Object Files
 entries, _ := os.ReadDir(".")
 count := len(entries)
 currentfiles = count

 if currentfiles > limit{ //Enforcing the Object Limit
 fmt.Println("You have reached the limit of this Database you need to create a new one.")
 os.Exit(1)
 }

}


func add(){
  //Function for Creating new Objects
  mng() 
  newfile := strconv.Itoa(currentfiles)
  err := os.WriteFile(newfile, []byte(newname), 0666)
  if err != nil {
  fmt.Println("There was an Error when trying to create your Object:", err)	
  log.Fatal(err)
}

}

func delob(){
 //Function for Deleting Objects by Number
  err := os.Remove(del)
  if err != nil {
  fmt.Println("There was an Error deleting the Object:",err)
  return
  }

 fmt.Println("Object was deleted: ",del)	
}


//func edit(){



	
//}













/*
In Progress.

func search(){





	
}



*/


