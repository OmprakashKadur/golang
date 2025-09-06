package basics

func main(){
// 	What is a Constant?
    // A constant is a value that cannot change during program execution.
    // Declared with the const keyword.
    // Can be typed or untyped.
   // no shortcut declaration (:=) for constants.

// 2. Syntax
	// const name = value
    // const typedName string = "Hello"
	// const Pi = 3.14159     // untyped
    // const Greeting string = "Hi" // typed


// Untyped vs Typed Constants
    //Untyped - Can take the type of the context where they are used
      // const x = 42 // untyped int
      // var y float64 = x // x automatically becomes float64

    // Typed- Fixed type at declaration.
      //const z int = 42
      // var w float64 = z  // ❌ compile error


     // Multiple Constants
    // const (
    //     A = 1
    //     B = 2
    //     C = "Hello"
    // )

    // Constant Expressions- Must be deterministic at compile time (not runtime values).
   //  const result = 10 * 20
     // const fail = math.Sqrt(4) // ❌ not allowed

    // println("Constant Result:", result)

    // iota (Enumerator in Go)

     // Special identifier for auto-incrementing constants.
     // Resets to 0 in each const block.
     // const (
     //     A = iota // 0
     //     B        // 1
     //     C        // 2
     // )

     // Skipping values:
        // const (
        //     X = iota      // 0
        //     _             // skip 1
        //     Y             // 2
        //     Z = iota * 10 // 30
        // )
  // Typed Constant Groups with iota : Bitmasks:

      //   const (
      //     Read  = 1 << iota // 1 (0001)
      //     Write             // 2 (0010)
      //     Execute           // 4 (0100)
      // )

}