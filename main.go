package main

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/pioruner/kortex/manager"
	pb "github.com/pioruner/kortex/proto/gen"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedPollerServiceServer
	mgr *manager.Manager
}

func (s *server) StreamMeasurements(_ *pb.Empty, stream pb.PollerService_StreamMeasurementsServer) error {
	ctx := stream.Context()
	ch := make(chan manager.Measurement, 100)
	go s.mgr.Stream(ctx, ch)

	for {
		select {
		case <-ctx.Done():
			return nil
		case m := <-ch:
			msg := &pb.Measurement{
				DeviceId:  m.DeviceID,
				Timestamp: m.Timestamp.Unix(),
				Value:     m.Value,
			}
			if err := stream.Send(msg); err != nil {
				return err
			}
		}
	}
}

func main() {
	log.Println("Starting device poller...")

	mgr := manager.NewManager()
	mgr.Start()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen failed: %v", err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterPollerServiceServer(grpcServer, &server{mgr: mgr})

	go func() {
		log.Println("gRPC server on :50051")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC failed: %v", err)
		}
	}()

	// CLI-интерфейс для демонстрации
	for {
		var cmd string
		fmt.Print("Command [start|stop|restart|exit]: ")
		fmt.Scanln(&cmd)
		switch cmd {
		case "start":
			mgr.Start()
		case "stop":
			mgr.Stop()
		case "restart":
			mgr.Restart()
		case "exit":
			mgr.Stop()
			grpcServer.GracefulStop()
			return
		default:
			fmt.Println("Unknown command")
		}
		time.Sleep(200 * time.Millisecond)
	}
}
