
package gen

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)


const _ = grpc.SupportPackageIsVersion9

const (
	InternService_GetIntern_FullMethodName = "/proto.InternService/GetIntern"
)

type InternServiceClient interface {
	
	GetIntern(ctx context.Context, in *InternRequest, opts ...grpc.CallOption) (*InternListResponse, error)
}

type internServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewInternServiceClient(cc grpc.ClientConnInterface) InternServiceClient {
	return &internServiceClient{cc}
}

func (c *internServiceClient) GetIntern(ctx context.Context, in *InternRequest, opts ...grpc.CallOption) (*InternListResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(InternListResponse)
	err := c.cc.Invoke(ctx, InternService_GetIntern_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}


type InternServiceServer interface {
	
	GetIntern(context.Context, *InternRequest) (*InternListResponse, error)
	mustEmbedUnimplementedInternServiceServer()
}


type UnimplementedInternServiceServer struct{}

func (UnimplementedInternServiceServer) GetIntern(context.Context, *InternRequest) (*InternListResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetIntern not implemented")
}
func (UnimplementedInternServiceServer) mustEmbedUnimplementedInternServiceServer() {}
func (UnimplementedInternServiceServer) testEmbeddedByValue()                       {}



type UnsafeInternServiceServer interface {
	mustEmbedUnimplementedInternServiceServer()
}

func RegisterInternServiceServer(s grpc.ServiceRegistrar, srv InternServiceServer) {
	
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&InternService_ServiceDesc, srv)
}

func _InternService_GetIntern_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(InternRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InternServiceServer).GetIntern(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InternService_GetIntern_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InternServiceServer).GetIntern(ctx, req.(*InternRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var InternService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "proto.InternService",
	HandlerType: (*InternServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetIntern",
			Handler:    _InternService_GetIntern_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/intern.proto",
}
