package watermill

//go:generate avrogen -encoders -pkg watermill -o events_gen.go -tags json:camel linkUpdateEvent.avsc
