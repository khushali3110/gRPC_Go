@echo off
cd /d C:\Users\hp\Desktop\task\Day4\grpc-go
grpcurl -plaintext -d "{\"id\":\"101\"}" localhost:50051 proto.InternService/GetIntern
