package rebconnect_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	rebconnect "github.com/ppouria/rebconnect-api"
)

func Example() {
	c, err := rebconnect.FromEnv() // REBCONNECT_ADDR, and REBCONNECT_KEY or REBCONNECT_KEY_FILE
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	st, err := c.Status(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if st.State == rebconnect.StateIdle {
		st, err = c.ConnectLast(ctx)
	} else {
		st, err = c.Disconnect(ctx)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(st.State)
}

// Speed-test the profiles of group 3 whose names match DE or NL, then connect the fastest.
func ExampleClient_RunTest() {
	c, err := rebconnect.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	job, err := c.RunTest(ctx, rebconnect.TestSpeed, rebconnect.SelectGroup(3, "DE|NL"))
	if err != nil {
		log.Fatal(err)
	}
	best, fastest := -1, int64(0)
	for _, p := range job.Results {
		if p.DownloadBPS > fastest {
			best, fastest = p.ID, p.DownloadBPS
		}
	}
	if best < 0 {
		log.Fatal("no profile passed the speed test")
	}
	if _, err := c.Connect(ctx, best); err != nil {
		log.Fatal(err)
	}
}

// Connect the profile with the lowest latency in the group RebConnect shows, retesting
// results older than ten minutes.
func ExampleClient_ConnectLowestLatency() {
	c, err := rebconnect.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	st, err := c.ConnectLowestLatency(ctx, rebconnect.Selection{}, rebconnect.MaxAge(10*time.Minute))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(st.State, st.Profile.Name)
}

func ExampleErrorCode() {
	c, err := rebconnect.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	_, err = c.Connect(context.Background(), 12)
	switch {
	case err == nil:
	case rebconnect.ErrorCode(err) == rebconnect.CodeBusy:
		fmt.Println("RebConnect is busy starting or stopping a profile")
	case errors.Is(err, rebconnect.ErrRejected):
		fmt.Println("wrong key")
	default:
		log.Fatal(err)
	}
}

// A Session sends several requests over one connection.
func ExampleClient_Dial() {
	c, err := rebconnect.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	s, err := c.Dial(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()

	groups, err := s.Groups(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, g := range groups {
		profiles, err := s.Profiles(ctx, rebconnect.SelectGroup(g.ID, ""))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(g.Name, len(profiles))
	}
}
