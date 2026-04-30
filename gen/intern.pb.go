

package gen

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (

	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type InternRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *InternRequest) Reset() {
	*x = InternRequest{}
	mi := &file_proto_intern_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InternRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InternRequest) ProtoMessage() {}

func (x *InternRequest) ProtoReflect() protoreflect.Message {
	mi := &file_proto_intern_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*InternRequest) Descriptor() ([]byte, []int) {
	return file_proto_intern_proto_rawDescGZIP(), []int{0}
}

func (x *InternRequest) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

type InternResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name          string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Email         string                 `protobuf:"bytes,3,opt,name=email,proto3" json:"email,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *InternResponse) Reset() {
	*x = InternResponse{}
	mi := &file_proto_intern_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InternResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InternResponse) ProtoMessage() {}

func (x *InternResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_intern_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*InternResponse) Descriptor() ([]byte, []int) {
	return file_proto_intern_proto_rawDescGZIP(), []int{1}
}

func (x *InternResponse) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *InternResponse) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *InternResponse) GetEmail() string {
	if x != nil {
		return x.Email
	}
	return ""
}


type InternListResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Interns       []*InternResponse      `protobuf:"bytes,1,rep,name=interns,proto3" json:"interns,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *InternListResponse) Reset() {
	*x = InternListResponse{}
	mi := &file_proto_intern_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InternListResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InternListResponse) ProtoMessage() {}

func (x *InternListResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_intern_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*InternListResponse) Descriptor() ([]byte, []int) {
	return file_proto_intern_proto_rawDescGZIP(), []int{2}
}

func (x *InternListResponse) GetInterns() []*InternResponse {
	if x != nil {
		return x.Interns
	}
	return nil
}

var File_proto_intern_proto protoreflect.FileDescriptor

const file_proto_intern_proto_rawDesc = "" +
	"\n" +
	"\x12proto/intern.proto\x12\x05proto\"\x1f\n" +
	"\rInternRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\"J\n" +
	"\x0eInternResponse\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x12\n" +
	"\x04name\x18\x02 \x01(\tR\x04name\x12\x14\n" +
	"\x05email\x18\x03 \x01(\tR\x05email\"E\n" +
	"\x12InternListResponse\x12/\n" +
	"\ainterns\x18\x01 \x03(\v2\x15.proto.InternResponseR\ainterns2M\n" +
	"\rInternService\x12<\n" +
	"\tGetIntern\x12\x14.proto.InternRequest\x1a\x19.proto.InternListResponseB\aZ\x05./genb\x06proto3"

var (
	file_proto_intern_proto_rawDescOnce sync.Once
	file_proto_intern_proto_rawDescData []byte
)

func file_proto_intern_proto_rawDescGZIP() []byte {
	file_proto_intern_proto_rawDescOnce.Do(func() {
		file_proto_intern_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_proto_intern_proto_rawDesc), len(file_proto_intern_proto_rawDesc)))
	})
	return file_proto_intern_proto_rawDescData
}

var file_proto_intern_proto_msgTypes = make([]protoimpl.MessageInfo, 3)
var file_proto_intern_proto_goTypes = []any{
	(*InternRequest)(nil),      // 0: proto.InternRequest
	(*InternResponse)(nil),     // 1: proto.InternResponse
	(*InternListResponse)(nil), // 2: proto.InternListResponse
}
var file_proto_intern_proto_depIdxs = []int32{
	1, 
	0, 
	2, 
	2, 
	1, 
	1, 
	1, 
	0, 
}

func init() { file_proto_intern_proto_init() }
func file_proto_intern_proto_init() {
	if File_proto_intern_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_proto_intern_proto_rawDesc), len(file_proto_intern_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   3,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_proto_intern_proto_goTypes,
		DependencyIndexes: file_proto_intern_proto_depIdxs,
		MessageInfos:      file_proto_intern_proto_msgTypes,
	}.Build()
	File_proto_intern_proto = out.File
	file_proto_intern_proto_goTypes = nil
	file_proto_intern_proto_depIdxs = nil
}
