#ifndef METABOX_REMOTE_MQH
#define METABOX_REMOTE_MQH

#include "bridge.mqh"

#define METABOX_DATAGRAM 65504
#define METABOX_PING_SIZE (METABOX_HEADER_SIZE + METABOX_RECORD_SIZE)

// NOTE: metabox_udp.dll lies next to the expert. A thread of it answers the pings of metabox at
// NOTE: once, also while the expert waits for its next event (pkg/ports/mql5/dll/udp.c).
#import "metabox_udp.dll"
int MetaboxUdpOpen(ushort localPort, string host, ushort port, uint magic, int pingSize,
                   ushort ping, ushort pong, int silence);
int MetaboxUdpExchange(int link, uchar &request[], int size, uchar &response[], int capacity,
                       int timeout);
void MetaboxUdpBegin(int link);
void MetaboxUdpEnd(int link);
void MetaboxUdpClose(int link);
#import

class CMetaboxRemote : public CMetaboxTransport {
public:
    int link;
    int timeout;

    CMetaboxRemote() : link(0), timeout(0) {}
    ~CMetaboxRemote() {
        Close();
    }

    // NOTE: silence: the pings go unanswered when the expert has not called the link for longer
    // NOTE: (milliseconds, 0: never), so a hung expert does not look alive to metabox.
    bool Open(const ushort localPort, const string host, const ushort port, const int wait,
              const int silence = 0) {
        timeout = wait;
        int result = MetaboxUdpOpen(localPort, host, port, METABOX_MAGIC, METABOX_PING_SIZE,
                                    METABOX_KIND_PING, METABOX_KIND_PONG, silence);
        if (result <= 0) {
            PrintFormat("metabox: failed to open UDP port %u (%d)", localPort, -result);
            return false;
        }
        link = result;
        return true;
    }

    void Close() {
        if (link > 0)
            MetaboxUdpClose(link);
        link = 0;
    }

    // NOTE: Begin and End mark an event of the expert: a pong tells metabox how long the expert
    // NOTE: is in its current event.
    void Begin() {
        if (link > 0)
            MetaboxUdpBegin(link);
    }

    void End() {
        if (link > 0)
            MetaboxUdpEnd(link);
    }

    virtual bool Exchange(CMetaboxPacket &request, CMetaboxPacket &response) {
        if (link <= 0 || request.size > METABOX_DATAGRAM)
            return false;
        if (ArraySize(response.data) < METABOX_DATAGRAM)
            ArrayResize(response.data, METABOX_DATAGRAM);
        int size = MetaboxUdpExchange(link, request.data, request.size, response.data,
                                      METABOX_DATAGRAM, timeout);
        return size > 0 && response.Load(size);
    }
};

#endif
