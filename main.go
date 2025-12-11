package main 
import(
	"fmt"
	"net"
	"strings"
)

func main(){
	// Starting up a tcp server for the requests and responses status to be heard at the port been mentioned and return an error when found
	fmt.Println("Listening on port :6379")
	//creating a new server
	l, err:= net.Listen("tcp", ":6379")
	if err!= nil{
		fmt.Println(err)
		return 
	}

	aof, err := NewAof("database.aof")	// creating a new AOF file to store the data persistently
	if err != nil {
		fmt.Println(err)
		return
	}
	defer aof.Close()


	// Accepting & listenning to connection 
	conn, err:= l.Accept()
	if err!= nil{
		fmt.Println(err)
		return 
	}

	defer conn.Close()

	aof.Read(func(value Value) {
		command := strings.ToUpper(value.array[0].bulk)	// first element to get its command in upper case
		args := value.array[1:]	// rest of the elements as arguments

		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			return
		}

		handler(args)
	})

	for{
		resp := NewResp(conn)	// received the request from the client
		value, err := resp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}

		if value.typ != "array"{	// Validated if the commdn is in array 
			fmt.Println("Invalid request, expected array")
			continue
		}

		if len(value.array) == 0{	// validate id the array isn't empty 
			fmt.Println("Empty array received")
			continue
		}
		command:= strings.ToUpper(value.array[0].bulk)	// picked the first elemnt of array and converted it to upper case
		args:= value.array[1:]	// first element we alreasy picked int he previous line Now the rest of the elemnts will just be arguments


		writer := NewWriter(conn)	// defined writer while assigning it to the NewWritter command adn asigning commands received form the connection we built to this writer

		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			writer.Write(Value{typ: "string", str: ""})
			continue
		}

		if command == "SET" || command == "HSET" {	// to ensure that whener we are setting any key with a value or an hashmap of keys to values, we write ti to our AOF file for persistence
			aof.Write(value)
		}

		result := handler(args)
		writer.Write(result)
	}
}

