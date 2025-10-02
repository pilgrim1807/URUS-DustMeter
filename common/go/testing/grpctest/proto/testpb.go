package testpb

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Сообщения
type TestRequest struct {
	Msg string
}
type TestResponse struct {
	Msg string
}

// --- Сервис (как его ожидают тесты) ---

type TestServiceServer interface {
	TestHandler(context.Context, *TestRequest) (*TestResponse, error)
	TestMessage(context.Context, *TestRequest) (*TestResponse, error)
	TestStreamHandler(TestService_TestStreamHandlerServer) error
}

type UnimplementedTestServiceServer struct{}

func (UnimplementedTestServiceServer) TestHandler(context.Context, *TestRequest) (*TestResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "unimplemented")
}
func (UnimplementedTestServiceServer) TestMessage(context.Context, *TestRequest) (*TestResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "unimplemented")
}
func (UnimplementedTestServiceServer) TestStreamHandler(TestService_TestStreamHandlerServer) error {
	return status.Errorf(codes.Unimplemented, "unimplemented")
}

// Регистрация
func RegisterTestServiceServer(s grpc.ServiceRegistrar, srv TestServiceServer) {
	s.RegisterService(&grpc.ServiceDesc{
		ServiceName: "testpb.TestService",
		HandlerType: (*TestServiceServer)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "TestHandler", Handler: _TestHandler_Handler},
			{MethodName: "TestMessage", Handler: _TestMessage_Handler},
		},
		Streams: []grpc.StreamDesc{
			{
				StreamName:    "TestStreamHandler",
				Handler:       _TestStreamHandler_Handler,
				ServerStreams: true,
				ClientStreams: true,
			},
		},
		Metadata: "test.proto",
	}, srv)
}

func _TestHandler_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TestRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TestServiceServer).TestHandler(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/testpb.TestService/TestHandler",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TestServiceServer).TestHandler(ctx, req.(*TestRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _TestMessage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TestRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TestServiceServer).TestMessage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/testpb.TestService/TestMessage",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TestServiceServer).TestMessage(ctx, req.(*TestRequest))
	}
	return interceptor(ctx, in, info, handler)
}

type TestService_TestStreamHandlerServer interface {
	grpc.ServerStream
	Send(*TestResponse) error
	Recv() (*TestRequest, error)
}

type testStreamHandlerServer struct {
	grpc.ServerStream
}

func (x *testStreamHandlerServer) Send(m *TestResponse) error {
	return x.ServerStream.SendMsg(m)
}
func (x *testStreamHandlerServer) Recv() (*TestRequest, error) {
	m := new(TestRequest)
	if err := x.ServerStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func _TestStreamHandler_Handler(srv interface{}, stream grpc.ServerStream) error {
	return srv.(TestServiceServer).TestStreamHandler(&testStreamHandlerServer{stream})
}

// --- Клиент (для тестов) ---

type TestServiceClient interface {
	TestHandler(ctx context.Context, in *TestRequest, opts ...grpc.CallOption) (*TestResponse, error)
	TestMessage(ctx context.Context, in *TestRequest, opts ...grpc.CallOption) (*TestResponse, error)
	TestStreamHandler(ctx context.Context, opts ...grpc.CallOption) (TestService_TestStreamHandlerClient, error)
}

type testServiceClient struct {
	cc *grpc.ClientConn
}

func NewTestServiceClient(cc *grpc.ClientConn) TestServiceClient {
	return &testServiceClient{cc}
}

func (c *testServiceClient) TestHandler(ctx context.Context, in *TestRequest, opts ...grpc.CallOption) (*TestResponse, error) {
	out := new(TestResponse)
	err := c.cc.Invoke(ctx, "/testpb.TestService/TestHandler", in, out, opts...)
	return out, err
}
func (c *testServiceClient) TestMessage(ctx context.Context, in *TestRequest, opts ...grpc.CallOption) (*TestResponse, error) {
	out := new(TestResponse)
	err := c.cc.Invoke(ctx, "/testpb.TestService/TestMessage", in, out, opts...)
	return out, err
}

type TestService_TestStreamHandlerClient interface {
	grpc.ClientStream
	Send(*TestRequest) error
	Recv() (*TestResponse, error)
}

type testServiceTestStreamHandlerClient struct {
	grpc.ClientStream
}

func (x *testServiceTestStreamHandlerClient) Send(m *TestRequest) error {
	return x.ClientStream.SendMsg(m)
}
func (x *testServiceTestStreamHandlerClient) Recv() (*TestResponse, error) {
	m := new(TestResponse)
	if err := x.ClientStream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *testServiceClient) TestStreamHandler(ctx context.Context, opts ...grpc.CallOption) (TestService_TestStreamHandlerClient, error) {
	stream, err := c.cc.NewStream(ctx, &grpc.StreamDesc{
		StreamName:    "TestStreamHandler",
		ServerStreams: true,
		ClientStreams: true,
	}, "/testpb.TestService/TestStreamHandler", opts...)
	if err != nil {
		return nil, err
	}
	return &testServiceTestStreamHandlerClient{stream}, nil
}
