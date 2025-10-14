package main

import (
	//"log"
	//"net"

	"github.com/pioruner/kortex/manager"
	"github.com/pioruner/kortex/pkg/termex"
	pb "github.com/pioruner/kortex/proto/gen"
	//"github.com/pioruner/kortex/ui"
	//"google.golang.org/grpc/reflection"
	//"google.golang.org/grpc"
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
	// log.Println("Starting Device Poller...")

	// mgr := manager.NewManager()
	// mgr.Start()

	// lis, err := net.Listen("tcp", ":50051")
	// if err != nil {
	// 	log.Fatalf("listen failed: %v", err)
	// }

	// grpcServer := grpc.NewServer()
	// pb.RegisterPollerServiceServer(grpcServer, &server{mgr: mgr})
	// reflection.Register(grpcServer)

	// go func() {
	// 	log.Println("gRPC server running on :50051")
	// 	if err := grpcServer.Serve(lis); err != nil {
	// 		log.Fatalf("gRPC failed: %v", err)
	// 	}
	// }()

	// // запускаем tray
	// ui.RunTray(mgr, func() {
	// 	log.Println("Tray exited, shutting down...")
	// 	mgr.Stop()
	// 	grpcServer.GracefulStop()
	// })
	termex.LoadSetts("", "")
}
