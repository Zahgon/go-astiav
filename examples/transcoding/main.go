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
	input  = flag.String("i", "", "the input path")
	output = flag.String("o", "", "the output path")
)

var (
	c                   = astikit.NewCloser()
	inputFormatContext  *astiav.FormatContext
	outputFormatContext *astiav.FormatContext
	streams             = make(map[int]*stream) // Indexed by input stream index
)

type stream struct {
	buffersinkContext *astiav.BuffersinkFilterContext
	buffersrcContext  *astiav.BuffersrcFilterContext
	decCodec          *astiav.Codec
	decCodecContext   *astiav.CodecContext
	decFrame          *astiav.Frame
	decLastPTS        *int64
	encCodec          *astiav.Codec
	encCodecContext   *astiav.CodecContext
	encPkt            *astiav.Packet
	filterFrame       *astiav.Frame
	filterGraph       *astiav.FilterGraph
	inputStream       *astiav.Stream
	outputStream      *astiav.Stream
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
	if *input == "" || *output == "" {
		log.Println("Usage: <binary path> -i <input path> -o <output path>")
		return
	}

	// We use an astikit.Closer to free all resources properly
	defer c.Close()

	// Open input file
	if err := openInputFile(); err != nil {
		log.Println(fmt.Errorf("main: opening input file failed: %w", err))
		return
	}

	// Open output file
	if err := openOutputFile(); err != nil {
		log.Println(fmt.Errorf("main: opening output file failed: %w", err))
		return
	}

	// Init filters
	if err := initFilters(); err != nil {
		log.Println(fmt.Errorf("main: initializing filters failed: %w", err))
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

			// Get stream
			s, ok := streams[pkt.StreamIndex()]
			if !ok {
				return false
			}

			// Update packet
			pkt.RescaleTs(s.inputStream.TimeBase(), s.decCodecContext.TimeBase())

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

					// Filter, encode and write frame
					if err := filterEncodeWriteFrame(s.decFrame, s); err != nil {
						log.Println(fmt.Errorf("main: filtering, encoding and writing frame failed: %w", err))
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

	// Loop through streams
	for _, s := range streams {
		// Flush filter
		if err := filterEncodeWriteFrame(nil, s); err != nil {
			log.Println(fmt.Errorf("main: filtering, encoding and writing frame failed: %w", err))
			return
		}

		// Flush encoder
		if err := encodeWriteFrame(nil, s); err != nil {
			log.Println(fmt.Errorf("main: encoding and writing frame failed: %w", err))
			return
		}
	}

	// Write trailer
	if err := outputFormatContext.WriteTrailer(); err != nil {
		log.Println(fmt.Errorf("main: writing trailer failed: %w", err))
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

// Only process audio or video

// Create stream

// Find decoder

// Allocate codec context

// Update codec context

// Set framerate

// Open codec context

// Set time base

// Allocate frame

// Store stream

func openOutputFile() (err error) {
	_ = "STUB: not implemented"
	// Allocate output format context
	return nil
}

// Loop through streams

// Get stream

// Create output stream

// Get codec id

// Find encoder

// Allocate codec context

// Update codec context

// Update flags

// Open codec context

// Update codec parameters

// Update stream

// If this is a file, we need to use an io context

// Open io context

// Update output format context

// Write header

func initFilters() (err error) {
	_ = "STUB: not implemented"
	// Loop through output streams
	return nil
}

// Allocate graph

// Allocate outputs

// Allocate inputs

// Create buffersrc context parameters

// Switch on media type

// Check filters

// Create filter contexts

// Set buffersrc context parameters

// Initialize buffersrc context

// Update outputs

// Update inputs

// Parse

// Configure

// Allocate frame

// Allocate packet

func filterEncodeWriteFrame(f *astiav.Frame, s *stream) (err error) {
	_ = "STUB: not implemented"
	// Add frame
	return nil
}

// Loop

// We use a closure to unreference the frame

// Get frame

// Make sure to unreference the frame

// Reset picture type

// Encode and write frame

func encodeWriteFrame(f *astiav.Frame, s *stream) (err error) {
	_ = "STUB: not implemented"
	// Send frame
	return nil
}

// Loop

// We use a closure to ease unreferencing the packet

// Receive packet

// Make sure to unreference packet

// Update pkt

// Write frame
