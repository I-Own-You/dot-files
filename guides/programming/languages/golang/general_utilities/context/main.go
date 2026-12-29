package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

// 1. context carries a deadline, cancellation signal, and request-scoped values across API boundaries
// 2. context methods are safe for simultaneous use by multiple goroutines

// non http example:
type ctxKey string

func main() {
	nonHTTPExample()
	// httpExample()
}

func nonHTTPExample() {

	// context.Background():
	// 						1. is the root of any Context tree
	// 						2. returns an empty Context
	//						3. it is never canceled
	//						4. has no deadline
	// 						5. has no values
	//
	// Background() is typically used in (main/init/tests) as the top-level Context for incoming requests.
	rootCtx := context.Background()

	// WithValue() returns:
	//  		  1. provides a way to associate request-scoped values with a Context
	//			  2. returns a derived Context of parent whose Value method returns val for key.
	//
	// use this only for API requests
	ctxWithValue := context.WithValue(rootCtx, ctxKey("userID"), 42)

	// WithCancel() returns:
	//  	 1. derived Context values that can be canceled sooner than the parent Context.
	//  	 2. a copy of parent whose Done channel is closed as soon as parent.Done is closed or
	//			cancel() of the derived context is called.
	ctx, cancel := context.WithCancel(ctxWithValue)
	defer cancel() // always defer cancel to release resources

	// WithTimeout() returns:
	//  		1. a copy of parent whose Done channel is closed as soon as parent.Done is closed,
	//  		   cancel() is called, or timeout elapses.
	//
	// 1. timeout starts on this line after .WithTimeout() is invoked
	// 2. the timer does not pause if the current goroutine pauses, blocks, or whatever.
	//
	//    so if after this line you would have time.Sleep(time.Second*10), after 3 seconds
	//    the context is closed because of timeout even though the goroutine will sleep for 7 seconds still
	ctxTimeout, cancelTimeout := context.WithTimeout(ctx, 3*time.Second)
	defer cancelTimeout()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 1; i <= 5; i++ {
			select {
			// .Done() returns a channel that is closed when context is canceled or times out.
			case <-ctxTimeout.Done():
				// .Err() indicates why this context was canceled, after done channel is closed.
				fmt.Println("Worker stopped:", ctxTimeout.Err())
				return
			default:
				// returns the time when this Context will be canceled, if any.
				// whenIsDeadline, isDeadlineSet := ctxTimeout.Deadline()
				//
				// in our case the second variable will be false since we defined ctxTimeout with a timeout
				// and not a deadlnie.
				//
				// .WithDeadline() returns a derived context from the parent with a cancel of the deadline
				// ctxTimeout, cancelDeadline := context.WithDeadline(ctxTimeout, time.Now().Add(time.Second*2))

				// .Value() returns the value associated with key or nil if none.
				fmt.Println("Working...", i, "UserID:", ctxTimeout.Value(ctxKey("userID")))
				time.Sleep(1 * time.Second)
			}
		}
		fmt.Println("Work finished successfully")
	}()

	// uncomment to test parent cancel
	// cancel()

	// wait for the worker, otherwise main exits before the timeout is ever seen
	<-done
	fmt.Println("Main function exiting")
}

func httpExample() {
	mux := http.NewServeMux()
	mux.HandleFunc("/process", processHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("Server listening on http://localhost:8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func processHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		userID = "anonymous"
	}
	ctx = context.WithValue(ctx, ctxKey("userID"), userID)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)

		for i := 1; i <= 10; i++ {
			select {
			case <-ctx.Done():
				fmt.Println("Processing stopped:", ctx.Err())
				return
			default:
				fmt.Println("Processing step", i, "for user", ctx.Value(ctxKey("userID")))
				time.Sleep(500 * time.Millisecond)
			}
		}

		fmt.Println("Processing finished successfully for user", ctx.Value(ctxKey("userID")))
	}()

	select {
	case <-done:
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Processing finished successfully"))
	case <-ctx.Done():
		err := ctx.Err()
		fmt.Println("Request finished early:", err)
		http.Error(w, err.Error(), http.StatusRequestTimeout)
	}

}

// 1. contexts should not be stored inside a struct type, but instead passed to each function that needs it
//
//    1. in rare cases, you can store it in struct, for compatibility mode or whatever.
//    2. if you added a context in struct you will still assign the context from
//		 a function parameter to it (you better do).
//	  3. context in a struct is really a bad practice
//		 because a context for a struct could be accessed from anywhere.
//       in the code, which makes it less versatile and even dangerous to break something.
//
// 2. you should always cancel context to retrieve resources from it
//
//     1. even if context was created locally inside a goroutine,
//        GC wont cleanup until its closed/canceled/timeout passed.
//	   2. so if you close it right away then GC gets resources and free it,
//     3. if you did it through WithTimeout and exit earlier,
//        the timeout still exists and GC will only free resources after that timeout
//
// 3. the key from the context value is concurrent safe, but the actual value is NOT, it means:
//
//    1. ctx := WithValue(context.Background(), "myKey", myMap),
//       "myKey" is safe to access in different goroutines,
// 	     myMap is NOT, you should make it safe with syncing, .etc.
//
//    2. use custom types for keys to avoid collisions:
//
//		 type myPrivate string
//		 const a myPrivate = "myKey"
//       WithValue(ctx, a, "myVal")
//
//		 the evading technique here is that even if 2 people use "myKey"
//       it wont collied because myPrivate("myVal") != string("myVal") because
//		 the types are checked first, and then value, but 2 same myPrivate consts would overlap thought.
//
//    3. KEY must be of COMPARABLE type, VALUE can be of any type

// more useful things:
//
// 		1. context.WithoutCancel: when you need your derived context to not be canceled if the parent is cancelled
//		2. context.AfterFunc: when you need after a context is cancelled to run a function in a separate goroutine
// 		3. context.WithCancelCause + context.Cause: when you need to cancel with an error and retrieve that error
//		4. context.WithDeadlineCause: when you need a specific error cause of a deadline
//		5. context.WithTimeoutCause: when you need a specific error cause of a timeout
