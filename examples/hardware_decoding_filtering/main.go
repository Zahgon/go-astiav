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
	decoderCodecName       = flag.String("c", "", "the decoder codec name (e.g. h264_cuvid)")
	filter                 = flag.String("f", "", "the hardware filter")
	hardwareDeviceName     = flag.String("n", "", "the hardware device name (e.g. 0)")
	hardwareDeviceTypeName = flag.String("t", "", "the hardware device type (e.g. cuda)")
	input                  = flag.String("i", "", "the input path")
)

var (
	buffersinkContext     *astiav.BuffersinkFilterContext
	buffersrcContext      *astiav.BuffersrcFilterContext
	c                     = astikit.NewCloser()
	decCodec              *astiav.Codec
	decCodecContext       *astiav.CodecContext
	decLastPTS            *int64
	decodedHardwareFrame  *astiav.Frame
	filterGraph           *astiav.FilterGraph
	filteredHardwareFrame *astiav.Frame
	hardwareDeviceContext *astiav.HardwareDeviceContext
	inputStream           *astiav.Stream
	softwareFrame         *astiav.Frame
)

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
	if *input == "" || *hardwareDeviceTypeName == "" {
		log.Println("Usage: <binary path> -t <hardware device type> -i <input path> [-n <hardware device name> -c <decoder codec> -f <hardware filter>]")
		return
	}

	// We use an astikit.Closer to free all resources properly
	defer c.Close()

	// Get hardware device type
	hardwareDeviceType := astiav.FindHardwareDeviceTypeByName(*hardwareDeviceTypeName)
	if hardwareDeviceType == astiav.HardwareDeviceTypeNone {
		log.Println(errors.New("main: hardware device not found"))
		return
	}

	// Allocate packet
	pkt := astiav.AllocPacket()
	c.Add(pkt.Free)

	// Allocate decoded hardware frame
	decodedHardwareFrame = astiav.AllocFrame()
	c.Add(decodedHardwareFrame.Free)

	// Allocate software frame
	softwareFrame = astiav.AllocFrame()
	c.Add(softwareFrame.Free)

	// Allocate input format context
	inputFormatContext := astiav.AllocFormatContext()
	if inputFormatContext == nil {
		log.Println(errors.New("main: input format context is nil"))
		return
	}
	c.Add(inputFormatContext.Free)

	// Open input
	if err := inputFormatContext.OpenInput(*input, nil, nil); err != nil {
		log.Println(fmt.Errorf("main: opening input failed: %w", err))
		return
	}
	c.Add(inputFormatContext.CloseInput)

	// Find stream info
	if err := inputFormatContext.FindStreamInfo(nil); err != nil {
		log.Println(fmt.Errorf("main: finding stream info failed: %w", err))
		return
	}

	// Loop through streams
	hardwarePixelFormat := astiav.PixelFormatNone
	for _, is := range inputFormatContext.Streams() {
		// Only process video
		if is.CodecParameters().MediaType() != astiav.MediaTypeVideo {
			continue
		}

		// Merge decoder name with hardware device type name
		if *decoderCodecName == "" {
			*decoderCodecName = fmt.Sprintf("%s_%s", is.CodecParameters().CodecID().Name(), *hardwareDeviceTypeName)
		}

		// Update input stream
		inputStream = is

		// Find decoder
		decCodec = astiav.FindDecoderByName(*decoderCodecName)

		// No codec
		if decCodec == nil {
			log.Println(errors.New("main: codec is nil"))
			return
		}

		// Allocate codec context
		if decCodecContext = astiav.AllocCodecContext(decCodec); decCodecContext == nil {
			log.Println(errors.New("main: codec context is nil"))
			return
		}
		c.Add(decCodecContext.Free)

		// Update codec context
		if err := is.CodecParameters().ToCodecContext(decCodecContext); err != nil {
			log.Println(fmt.Errorf("main: updating codec context failed: %w", err))
			return
		}

		// Create hardware device context
		var err error
		if hardwareDeviceContext, err = astiav.CreateHardwareDeviceContext(hardwareDeviceType, *hardwareDeviceName, nil, 0); err != nil {
			log.Println(fmt.Errorf("main: creating hardware device context failed: %w", err))
			return
		}
		c.Add(hardwareDeviceContext.Free)

		hardwareFramesConstraints := hardwareDeviceContext.HardwareFramesConstraints()
		if hardwareFramesConstraints == nil {
			log.Println("main: hardware frames constraints is nil")
			return
		}
		defer hardwareFramesConstraints.Free()

		validHardwarePixelFormats := hardwareFramesConstraints.ValidHardwarePixelFormats()
		if len(validHardwarePixelFormats) == 0 {
			log.Println("main: no valid hardware pixel formats")
			return
		}
		hardwarePixelFormat = validHardwarePixelFormats[0]

		// Update decoder context
		decCodecContext.SetHardwareDeviceContext(hardwareDeviceContext)
		decCodecContext.SetPixelFormatCallback(func(pfs []astiav.PixelFormat) astiav.PixelFormat {
			for _, pf := range pfs {
				if pf == hardwarePixelFormat {
					return pf
				}
			}
			log.Println(errors.New("main: using hardware pixel format failed"))
			return astiav.PixelFormatNone
		})

		// Open decoder context
		if err := decCodecContext.Open(decCodec, nil); err != nil {
			log.Println(fmt.Errorf("main: opening decoder context failed: %w", err))
			return
		}
		break
	}

	// No video stream
	if inputStream == nil {
		log.Println("main: no video stream found")
		return
	}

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
			if pkt.StreamIndex() != inputStream.Index() {
				return false
			}

			// Send packet
			if err := decCodecContext.SendPacket(pkt); err != nil {
				log.Println(fmt.Errorf("main: sending packet failed: %w", err))
				return true
			}

			// Loop
			for {
				// We use a closure to ease unreferencing frames
				if stop := func() bool {
					// Receive frame
					if err := decCodecContext.ReceiveFrame(decodedHardwareFrame); err != nil {
						if !errors.Is(err, astiav.ErrEof) && !errors.Is(err, astiav.ErrEagain) {
							log.Println(fmt.Errorf("main: receiving frame failed: %w", err))
						}
						return true
					}

					// Make sure to unreference hardware frame
					defer decodedHardwareFrame.Unref()

					// Ignore frames with non monotonic PTS
					if decLastPTS != nil && *decLastPTS >= decodedHardwareFrame.Pts() {
						return false
					}
					decLastPTS = astikit.Int64Ptr(decodedHardwareFrame.Pts())

					// Invalid pixel format
					if decodedHardwareFrame.PixelFormat() != hardwarePixelFormat {
						log.Printf("main: invalid decoded pixel format %s, expected %s\n", decodedHardwareFrame.PixelFormat(), hardwarePixelFormat)
						return true
					}

					// No filter requested
					if *filter == "" {
						// Do something with hardware frame
						if err := doSomethingWithHardwareFrame(decodedHardwareFrame); err != nil {
							log.Println(fmt.Errorf("main: doing something with hardware frame failed: %w", err))
							return true
						}
						return false
					}

					// Make sure the filter is initialized
					// We need to wait for the first frame to be decoded before initializing the filter
					// since we need a valid hardware frames context
					if filterGraph == nil {
						if err := initFilter(); err != nil {
							log.Println(fmt.Errorf("main: initializing filter failed: %w", err))
							return true
						}
					}

					// Filter frame
					if err := filterFrame(); err != nil {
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

	// Done
	log.Println("done")
}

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

// Loop through filters

// Filter doesn't handle hardware devices

// Update hardware device context

// Parse

// Configure

// Allocate frame

func filterFrame() (err error) {
	_ = "STUB: not implemented"
	// Add frame
	return nil
}

// Loop

// We use a closure to ease unreferencing the frame

// Get frame

// Make sure to unrefernce the frame

// Do something with hardware frame

func doSomethingWithHardwareFrame(hardwareFrame *astiav.Frame) error {
	_ = "STUB: not implemented"
	// Transfer hardware data
	return nil
}

// Make sure to unreference software frame

// Update pts

// Do something with software frame
