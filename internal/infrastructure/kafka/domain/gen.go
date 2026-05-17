package domain

//go:generate avrogen -encoders -pkg domain -o update_events_gen.go -tags json:camel linkUpdateEvent.avsc
//go:generate avrogen -encoders -pkg domain -o link_processed_update_event_gen.go -tags json:camel linkProcessedUpdateEvent.avsc
//go:generate avrogen -encoders -pkg domain -o link_raw_update_event_gen.go -tags json:camel linkRawUpdateEvent.avsc
