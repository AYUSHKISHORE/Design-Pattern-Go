package main

import "fmt"

///////////////////////////////////////////////////////////////
// STEP 1: Define product interfaces
//
// These are the abstract product types.
// Business logic will depend on these interfaces,
// not on concrete AWS/GCP structs directly.
///////////////////////////////////////////////////////////////

// Storage is product type 1
type Storage interface {
	Save(file string)
}

// Queue is product type 2
type Queue interface {
	Publish(message string)
}

///////////////////////////////////////////////////////////////
// STEP 2: Create AWS product family
//
// These are AWS-specific concrete implementations
// of the product interfaces.
///////////////////////////////////////////////////////////////

// AWSStorage is AWS version of Storage
type AWSStorage struct{}

func (a AWSStorage) Save(file string) {
	fmt.Println("Saving file to AWS S3:", file)
}

// AWSQueue is AWS version of Queue
type AWSQueue struct{}

func (a AWSQueue) Publish(message string) {
	fmt.Println("Publishing message to AWS SQS:", message)
}

///////////////////////////////////////////////////////////////
// STEP 3: Create GCP product family
//
// These are GCP-specific concrete implementations
// of the same product interfaces.
///////////////////////////////////////////////////////////////

// GCPStorage is GCP version of Storage
type GCPStorage struct{}

func (g GCPStorage) Save(file string) {
	fmt.Println("Saving file to GCP Cloud Storage:", file)
}

// GCPQueue is GCP version of Queue
type GCPQueue struct{}

func (g GCPQueue) Publish(message string) {
	fmt.Println("Publishing message to GCP Pub/Sub:", message)
}

///////////////////////////////////////////////////////////////
// STEP 4: Define the Abstract Factory
//
// This is the most important part.
// It says:
// "Any cloud factory should know how to create
// a Storage and a Queue."
//
// This is called Abstract Factory because it is
// an abstraction for creating a FAMILY of related products.
///////////////////////////////////////////////////////////////

type CloudFactory interface {
	CreateStorage() Storage
	CreateQueue() Queue
}

///////////////////////////////////////////////////////////////
// STEP 5: Create concrete factories
//
// Each concrete factory returns a MATCHING FAMILY.
//
// AWSFactory returns:
// - AWSStorage
// - AWSQueue
//
// GCPFactory returns:
// - GCPStorage
// - GCPQueue
///////////////////////////////////////////////////////////////

// AWSFactory creates AWS family
type AWSFactory struct{}

func (a AWSFactory) CreateStorage() Storage {
	return AWSStorage{}
}

func (a AWSFactory) CreateQueue() Queue {
	return AWSQueue{}
}

// GCPFactory creates GCP family
type GCPFactory struct{}

func (g GCPFactory) CreateStorage() Storage {
	return GCPStorage{}
}

func (g GCPFactory) CreateQueue() Queue {
	return GCPQueue{}
}

///////////////////////////////////////////////////////////////
// STEP 6: Business logic
//
// Business logic depends only on abstractions:
// - CloudFactory
// - Storage
// - Queue
//
// It does NOT care whether the actual provider is AWS or GCP.
///////////////////////////////////////////////////////////////

func runApp(factory CloudFactory) {
	// Ask the factory to create a matching family of products
	storage := factory.CreateStorage()
	queue := factory.CreateQueue()

	// Use the products through interfaces
	storage.Save("resume.pdf")
	queue.Publish("file uploaded")
}

///////////////////////////////////////////////////////////////
// STEP 7: Main
//
// Change only one line to switch the whole product family.
//
// AWSFactory  -> AWSStorage + AWSQueue
// GCPFactory  -> GCPStorage + GCPQueue
///////////////////////////////////////////////////////////////

func main() {
	// Choose one family
	var factory CloudFactory = AWSFactory{}
	// var factory CloudFactory = GCPFactory{}

	runApp(factory)
}
