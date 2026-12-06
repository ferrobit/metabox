#ifndef METABOX_REMOTE_MQH
#define METABOX_REMOTE_MQH

#include "bridge.mqh"

#define METABOX_AF_INET 2
#define METABOX_SOCK_DGRAM 2
#define METABOX_IPPROTO_UDP 17
#define METABOX_SOL_SOCKET 0xFFFF
#define METABOX_SO_RCVTIMEO 0x1006
#define METABOX_INVALID_SOCKET 0xFFFFFFFFFFFFFFFF
#define METABOX_DATAGRAM 65504
#define METABOX_FIONREAD 0x4004667F
#define METABOX_PING_SIZE (METABOX_HEADER_SIZE + METABOX_RECORD_SIZE)

#import "ws2_32.dll"
int WSAStartup(ushort version, uchar &data[]);
int WSACleanup();
int WSAGetLastError();
ulong socket(int family, int type, int protocol);
int closesocket(ulong handle);
int bind(ulong handle, uchar &address[], int length);
int sendto(ulong handle, uchar &buffer[], int length, int flags, uchar &address[],
           int addressLength);
int recvfrom(ulong handle, uchar &buffer[], int length, int flags, uchar &address[],
             int &addressLength);
int setsockopt(ulong handle, int level, int name, int &value, int length);
int ioctlsocket(ulong handle, int command, uint &value);
uint inet_addr(uchar &text[]);
#import

class CMetaboxRemote : public CMetaboxTransport {
public:
    ulong handle;
    bool started;
    uchar server[];
    uchar source[];
    uchar scratch[];

    CMetaboxRemote() : handle(METABOX_INVALID_SOCKET), started(false) {}
    ~CMetaboxRemote() {
        Close();
    }

    void Address(uchar &address[], const string host, const ushort port) {
        ArrayResize(address, 16);
        ArrayInitialize(address, 0);
        address[0] = METABOX_AF_INET;
        address[2] = (uchar)(port >> 8);
        address[3] = (uchar)(port & 0xFF);
        uchar text[];
        StringToCharArray(host, text, 0, WHOLE_ARRAY, CP_ACP);
        uint ip = inet_addr(text);
        address[4] = (uchar)(ip & 0xFF);
        address[5] = (uchar)((ip >> 8) & 0xFF);
        address[6] = (uchar)((ip >> 16) & 0xFF);
        address[7] = (uchar)((ip >> 24) & 0xFF);
    }

    bool Open(const ushort localPort, const string host, const ushort port, const int timeout) {
        uchar startup[512];
        if (WSAStartup(0x0202, startup) != 0)
            return false;
        started = true;
        handle = socket(METABOX_AF_INET, METABOX_SOCK_DGRAM, METABOX_IPPROTO_UDP);
        if (handle == METABOX_INVALID_SOCKET)
            return false;
        int value = timeout;
        setsockopt(handle, METABOX_SOL_SOCKET, METABOX_SO_RCVTIMEO, value, 4);
        uchar local[];
        Address(local, "0.0.0.0", localPort);
        if (bind(handle, local, 16) != 0) {
            PrintFormat("metabox: failed to bind UDP port %u (%d)", localPort, WSAGetLastError());
            return false;
        }
        Address(server, host, port);
        return true;
    }

    void Close() {
        if (handle != METABOX_INVALID_SOCKET)
            closesocket(handle);
        handle = METABOX_INVALID_SOCKET;
        if (started)
            WSACleanup();
        started = false;
    }

    bool Same() {
        for (int index = 2; index < 8; index++)
            if (source[index] != server[index])
                return false;
        return true;
    }

    virtual bool Exchange(CMetaboxPacket &request, CMetaboxPacket &response) {
        if (handle == METABOX_INVALID_SOCKET || request.size > METABOX_DATAGRAM)
            return false;
        if (sendto(handle, request.data, request.size, 0, server, 16) != request.size)
            return false;
        if (ArraySize(response.data) < METABOX_DATAGRAM)
            ArrayResize(response.data, METABOX_DATAGRAM);
        ArrayResize(source, 16);
        while (true) {
            int length = 16;
            int size = recvfrom(handle, response.data, METABOX_DATAGRAM, 0, source, length);
            if (size <= 0)
                return false;
            if (Same() && !Answer(response.data, size))
                return response.Load(size);
        }
        return false;
    }

    // NOTE: Answer sends a ping of metabox back as a pong: metabox measures the time. The hash
    // NOTE: and the version are not checked, a connector of another version answers too.
    bool Answer(uchar &packet[], const int size) {
        if (size != METABOX_PING_SIZE)
            return false;
        MetaboxHeader header;
        if (!CharArrayToStruct(header, packet, 0) || header.magic != METABOX_MAGIC ||
            header.size != METABOX_PING_SIZE || header.kind != METABOX_KIND_PING)
            return false;
        header.kind = METABOX_KIND_PONG;
        uchar bytes[];
        StructToCharArray(header, bytes);
        ArrayCopy(packet, bytes, 0, 0, METABOX_HEADER_SIZE);
        sendto(handle, packet, size, 0, server, 16);
        return true;
    }

    // NOTE: Poll answers the pings that came while the expert waited for its next event and drops
    // NOTE: the rest: a late answer of metabox must not be taken for the answer of the next event.
    void Poll() {
        if (handle == METABOX_INVALID_SOCKET)
            return;
        if (ArraySize(scratch) < METABOX_DATAGRAM)
            ArrayResize(scratch, METABOX_DATAGRAM);
        ArrayResize(source, 16);
        uint pending = 0;
        while (ioctlsocket(handle, METABOX_FIONREAD, pending) == 0 && pending > 0) {
            int length = 16;
            int size = recvfrom(handle, scratch, METABOX_DATAGRAM, 0, source, length);
            if (size <= 0)
                return;
            if (Same())
                Answer(scratch, size);
        }
    }
};

#endif
