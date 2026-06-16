package database

import "github.com/IBM/sarama"

func foo() {
	return
}

func bla() {
	foo()                       // can jump to definition
	bar()                       // cannot jump to definition
	_ = []sarama.RecordHeader{} // cannot jump to definition
}
