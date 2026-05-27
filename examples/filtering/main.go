package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/asticode/go-astiav"
	"github.com/asticode/go-astikit"
)

var (
	input = flag.String("i", "", "the input path")
)

var (
	c                  = astikit.NewCloser()
	inputFormatContext *astiav.FormatContext
	s                  *stream
)

type stream struct {
	buffersinkContext *astiav.BuffersinkFilterContext
	buffersrcContext  *astiav.BuffersrcFilterContext
	decCodec          *astiav.Codec
	decCodecContext   *astiav.CodecContext
	decFrame          *astiav.Frame
	decLastPTS        *int64
	filterFrame       *astiav.Frame
	filterGraph       *astiav.FilterGraph
	inputStream       *astiav.Stream
	lastPts           int64
}

func main() {
	// Handle ffmpeg logs
	astiav.SetLogLevel(astiav.LogLevelDebug)
	astiav.SetLogCallback(func(c astiav.Classer, l astiav.LogLevel, fmt, msg string) {
		var cs string
		if c != nil {
			if cl := c.Class(); cl != nil {
				cs = " - class: " + cl.String()
			}
		}
		log.Printf("ffmpeg log: %s%s - level: %d\n", strings.TrimSpace(msg), cs, l)
	})

	// Parse flags
	flag.Parse()

	// Usage
	if *input == "" {
		log.Println("Usage: <binary path> -i <input path>")
		return
	}

	// We use an astikit.Closer to free all resources properly
	defer c.Close()

	// Open input file
	if err := openInputFile(); err != nil {
		log.Println(fmt.Errorf("main: opening input file failed: %w", err))
		return
	}

	// Init filter
	if err := initFilter(); err != nil {
		log.Println(fmt.Errorf("main: initializing filter failed: %w", err))
		return
	}

	// Allocate packet
	pkt := astiav.AllocPacket()
	c.Add(pkt.Free)

	// Loop through packets
	for {
		// We use a closure to ease unreferencing the packet
		if stop := func() bool {
			// Read frame
			if err := inputFormatContext.ReadFrame(pkt); err != nil {
				if !errors.Is(err, astiav.ErrEof) {
					log.Println(fmt.Errorf("main: reading frame failed: %w", err))
				}
				return true
			}

			// Make sure to unreference the packet
			defer pkt.Unref()

			// Invalid stream
			if pkt.StreamIndex() != s.inputStream.Index() {
				return false
			}

			// Send packet
			if err := s.decCodecContext.SendPacket(pkt); err != nil {
				log.Println(fmt.Errorf("main: sending packet failed: %w", err))
				return true
			}

			// Loop
			for {
				// We use a closure to ease unreferencing the frame
				if stop := func() bool {
					// Receive frame
					if err := s.decCodecContext.ReceiveFrame(s.decFrame); err != nil {
						if !errors.Is(err, astiav.ErrEof) && !errors.Is(err, astiav.ErrEagain) {
							log.Println(fmt.Errorf("main: receiving frame failed: %w", err))
						}
						return true
					}

					// Make sure to unreference the frame
					defer s.decFrame.Unref()

					// Ignore frames with non monotonic PTS
					if s.decLastPTS != nil && *s.decLastPTS >= s.decFrame.Pts() {
						return false
					}
					s.decLastPTS = astikit.Int64Ptr(s.decFrame.Pts())

					// Filter frame
					if err := filterFrame(s.decFrame, s); err != nil {
						log.Println(fmt.Errorf("main: filtering frame failed: %w", err))
						return true
					}
					return false
				}(); stop {
					break
				}
			}
			return false
		}(); stop {
			break
		}
	}

	// Flush filter
	if err := filterFrame(nil, s); err != nil {
		log.Println(fmt.Errorf("main: filtering frame failed: %w", err))
		return
	}

	// Done
	log.Println("done")
}

func openInputFile() (err error) {
	_ = "STUB: not implemented"
	// Allocate input format context
	return nil
}

// Open input

// Find stream info

// Loop through streams

// Only process video

// Create stream

// Find decoder

// Allocate codec context

// Update codec context

// Open codec context

// Allocate frame

// No video stream

func initFilter() (err error) {
	_ = "STUB: not implemented"
	// Allocate graph
	return nil
}

// Allocate outputs

// Allocate inputs

// Create buffersrc

// Create buffersink

// Create filter contexts

// Create buffersrc context parameters

// Set buffersrc context parameters

// Initialize buffersrc context

// Update outputs

// Update inputs

// Parse

// Configure

// Allocate frame

func filterFrame(f *astiav.Frame, s *stream) (err error) {
	_ = "STUB: not implemented"
	// Add frame
	return nil
}

// Loop

// We use a closure to ease unreferencing the frame

// Get frame

// Make sure to unrefernce the frame

// Do something with filtered frame
