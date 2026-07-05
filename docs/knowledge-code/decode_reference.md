# How to Decode JSON in Go (The 4 P's)

```go
// 1. PREPARE: Create the empty struct to hold the data
var reqBody previewTripRequest

// 2. PURGE: Schedule the cleanup IMMEDIATELY.
defer r.Body.Close()

// 3. SETUP: Create a new JSON decoder and hand it the request body
decoder := json.NewDecoder(r.Body)

// 4. PARSE: Attempt to decode the JSON into our empty struct
err := decoder.Decode(&reqBody)

// 5. PROTECT: Check if the parsing failed
if err != nil {
    http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
    return
}