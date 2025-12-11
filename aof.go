package main

import(
	"bufio"
)

type Aof struct {
	file *os.file	// to open file or create one if it doesnt exist
	rd *bdfio.Reader	// to read file
	mu sync.Mutex	// to handle concurrent writes thrrough lock unlock sync functions
}

func NewAof(path string)(*Aof, error){	// building NewAof method to store the resp and make the data persistance
	f, err := os.OpenFile(path, os.O_Create|os.O_RDWR, 0666)	// opening the file in read write mode and creating it if not present
	// here path is the string struct we have refered to while os.O_Create is the flag to create the file if not present
	// os.O_RDWR is the flag to open the file in read write mode and 0666 is the permission to read and write the file
	if err!= nil{
		return nil, err
	}

	aof := &Aof{
		file: f,
		rd: bufio.NewReader(f),
	}

	go func{	// goroutine to periodically sync the AOF file to disk
		for{	// here in this whole function we are locking the file while syncing and unlocking it after the operation is done & will put some sleep time at the end to make it less confusing or prone to race conditions
			aof.mu.Lock()
			aof.file.Sync()
			aof.mu.Unlock()
			time.SLeep(time.Second)
		}
	}()
	return aof, nil
}

func (aof *Aof) Close() error {	// to ensure it closes safely and smoothly without getting shut down when the process is over
	aof.mu.Lock()
	defer aof.mu.Unlock()

	return aof.file.Close()
}

func (aof *Aof) Write(value Value) error {	// to write the command to AOF file whenever we receive a req from client
	// we use v.Marshal() to write the command to the file in the same RESP format that we receive. 
	// This way, when we read the file later, we can parse these RESP lines and write them back to memory.
	aof.mu.Lock()
	defer aof.mu.Unlock()

	_, err := aof.file.Write(value.Marshal())
	if err != nil {
		return err
	}

	return nil
}

func (aof *Aof) Read(callback func(value Value)) error {	// we assumed that the aof file is valid, BUT IT MIGHT BE CORRUPTED!! so to resist it we might need to add a Read Method first to AOF struct
	aof.mu.Lock() 	// we locked and unlocked so quickly while reading as we dont want any write operation to happen while reading
	defer aof.mu.Unlock()

	resp := NewResp(aof.file)

	for {
		value, err := resp.Read()	// here we read the resp line by line and inthe error, in case of nil we callback the value to be written back to memory
		if err == nil {
			callback(value)// Our Read method here takes a callback function with an argument of type Value. We start an infinite loop to read the aof file. 
		}	// Note: files implement the io.Reader interface, hence why we can pass a connection in main.go and also pass a file here.


		if err == io.EOF {	// might say that the file is empty
			break
		}
		return err	// returning error if any other kind of error occurs
	}

	return nil
}