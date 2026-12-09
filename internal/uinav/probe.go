package uinav

import "io"

func Probe(writer io.Writer) error { return probe(writer) }
