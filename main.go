package main
import(
"fmt"
"os"
"log"
"strconv"
)


var cli bool = true //Turn this false and Import this to just use the Functions and not the cli
var opt int 
var newname string
var editnum int
var del string
var currentfiles int
var number int 

func main(){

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
 fmt.Scan(&editnum)
 case 3:
 fmt.Println("Enter the Object:")
 fmt.Scan(&del)
 delob()
 }

}

func mng(){
 //This Function Manages the Object Files
 entries, _ := os.ReadDir(".")
 count := len(entries)
 currentfiles = count
 if currentfiles > 32767{
 fmt.Println("You have reached the limit of this Database you need to create a new one.")

 	
 }
}


func add(){
  //Function for Creating new Objects
  mng() 
  newfile := strconv.Itoa(currentfiles)
  err := os.WriteFile(newfile, []byte(newname), 0666)
  if err != nil {
  log.Fatal(err)
  fmt.Println("There was an Error when trying to create your Object:", err)	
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









