package main 

import (
	"sync"
)

var Handlers = map[string]func([]Value)Value{
	"PING": ping,
    "GET": get,
    "SET": set,
    "HSET": hset,
    "HGET": hget,
    "HGETALL": hgetall,
    // hset and hget are the terms which are the hashmaps within a has map. they take the name of the hash followed byt he key and value. 
}


func ping(arg []Value) Value {
	return Value{typ: "string", str: "PONG"}
}

var SETs = map[string]string{}  // produced a map to store the key value pairs by SET emthod 
var SETsMu = sync.RWMutex{} // using Mutext to resist  LockIn our scope and unlock it after the operation is done

func set(args []Value) Value {  // will be working with the arguments but first will work with the first bit which'll act as the key for our value 
	if len(args) != 2 {	
    return Value{typ: "error", str: "ERR wrong number of arguments for 'set' command"}
	}

	key := args[0].bulk // picking the first element of the array as key
	value := args[1].bulk   // picking the second element of the array as value

	SETsMu.Lock()
	SETs[key] = value
	SETsMu.Unlock()

	return Value{typ: "string", str: "OK"}  // returning OK as a string after setting the key value pair successfully
}

func get(args []Value) Value {  // now it will be suing the get method after we have set up a key using SET method
	if len(args) != 1 {     // we'll just call thte function via the key used thus we'll expect the length of arguments to be 1
		return Value{typ: "error", str: "ERR wrong number of arguments for 'get' command"}
	}

	key := args[0].bulk // picking the first element of the array as key

	SETsMu.RLock()  // using RLock as we are just reading the value not writing it
	value, ok := SETs[key]  // calling the SET method defined
	SETsMu.RUnlock()

	if !ok {    // not ok means error as we deined the success code to return OK if everything ran perfect
		return Value{typ: "null"}
	}

	return Value{typ: "bulk", bulk: value}
}

var HSETs = map[string]map[string]string{}
var HSETsMu = sync.RWMutex{}

func hset(args []Value) Value {
	if len(args) != 3 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hset' command"}
	}

	hash := args[0].bulk
	key := args[1].bulk
	value := args[2].bulk

	HSETsMu.Lock()
	if _, ok := HSETs[hash]; !ok {
		HSETs[hash] = map[string]string{}
	}
	HSETs[hash][key] = value
	HSETsMu.Unlock()

	return Value{typ: "string", str: "OK"}
}

func hget(args []Value) Value {
	if len(args) != 2 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hget' command"}
	}

	hash := args[0].bulk
	key := args[1].bulk

	HSETsMu.RLock()
	value, ok := HSETs[hash][key]
	HSETsMu.RUnlock()

	if !ok {
		return Value{typ: "null"}
	}

	return Value{typ: "bulk", bulk: value}
}