package qgrpc

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"

	"github.com/opentracing/opentracing-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"

	"gopkg.qsoa.cloud/service"
)

type qGRpc struct {
	server *grpc.Server
}

var (
	gRpcService = &qGRpc{
		server: newServer(),
	}
)

func newServer() *grpc.Server {
	return grpc.NewServer(
		grpc.UnaryInterceptor(serverUnaryInterceptor),
		grpc.StreamInterceptor(serverStreamInterceptor),
		grpc.MaxRecvMsgSize(16<<20),
		grpc.MaxSendMsgSize(16<<20),
	)
}

func init() {
	service.RegisterService(gRpcService)
}

func (s *qGRpc) GetName() string {
	return "grpc"
}

func (s *qGRpc) Serve(l net.Listener, wg *sync.WaitGroup) {
	// Add reflection service
	reflection.Register(s.server)

	sigC := make(chan os.Signal, 1)
	signal.Notify(sigC, os.Interrupt)

	go func() {
		defer wg.Done()
		defer signal.Stop(sigC)
		<-sigC
		s.server.GracefulStop()
	}()

	go func() {
		if err := s.server.Serve(l); err != nil && err != grpc.ErrServerStopped {
			log.Fatalf("Cannot serve gRPC server: %v", err)
		}
	}()
}

func GetServer() *grpc.Server {
	return gRpcService.server
}

func serverUnaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		md = metadata.New(nil)
	}

	sCtx, err := opentracing.GlobalTracer().Extract(
		opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(md),
	)
	if err != nil {
		return nil, err
	}

	span := opentracing.StartSpan(info.FullMethod, opentracing.ChildOf(sCtx))
	defer span.Finish()

	span.SetTag("grpc", nil)

	return handler(opentracing.ContextWithSpan(ctx, span), req)
}

func serverStreamInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	md, ok := metadata.FromIncomingContext(ss.Context())
	if !ok {
		md = metadata.New(nil)
	}

	sCtx, err := opentracing.GlobalTracer().Extract(
		opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(md),
	)
	if err != nil {
		return err
	}

	span := opentracing.StartSpan(info.FullMethod, opentracing.ChildOf(sCtx))
	defer span.Finish()

	span.SetTag("grpc", nil)

	return handler(srv, ss)
}
