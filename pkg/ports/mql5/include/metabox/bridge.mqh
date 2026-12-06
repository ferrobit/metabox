#ifndef METABOX_BRIDGE_MQH
#define METABOX_BRIDGE_MQH

#include "functions.mqh"

class CMetaboxTransport {
public:
    virtual ~CMetaboxTransport() {}
    virtual bool Exchange(CMetaboxPacket &request, CMetaboxPacket &response) {
        return false;
    }
};

class CMetaboxBridge {
public:
    CMetaboxPacket incoming;
    CMetaboxPacket outgoing;
    CMetaboxTransport *transport;
    int status;
    int failures;
    bool quiet;

    CMetaboxBridge() : transport(NULL), status(0), failures(0), quiet(false) {}
    ~CMetaboxBridge() {
        SetTransport(NULL);
    }

    void SetTransport(CMetaboxTransport *value) {
        if (CheckPointer(transport) == POINTER_DYNAMIC)
            delete transport;
        transport = value;
    }

    int BeginEvent(const uint function, const int fixed) {
        outgoing.Reset();
        return outgoing.Begin(function, 0, 0, fixed);
    }

    bool Run(MetaboxReturn &result) {
        outgoing.End();
        outgoing.Finish(METABOX_KIND_EVENT);
        if (CheckPointer(transport) == POINTER_INVALID)
            return Fail("transport is not set");
        while (true) {
            if (!transport.Exchange(outgoing, incoming))
                return Fail("failed to exchange packet");
            ushort kind = incoming.kind;
            outgoing.Reset();
            for (int index = 0; index < incoming.count; index++) {
                uint function = incoming.Function(index);
                if (function == METABOX_RETURN) {
                    status = incoming.Status(index);
                    incoming.Get(index, result);
                } else if (!MetaboxExecute(incoming, index, outgoing)) {
                    failures++;
                    PrintFormat("metabox: failed to execute function %u", function);
                    outgoing.Begin(function, incoming.Sequence(index), ERR_INTERNAL_ERROR, 0);
                    outgoing.End();
                }
            }
            if (kind == METABOX_KIND_DONE)
                return true;
            if (kind != METABOX_KIND_CALLS)
                return Fail("unexpected packet kind");
            outgoing.Finish(METABOX_KIND_RESULTS);
        }
        return false;
    }

    bool Fail(const string text) {
        failures++;
        if (!quiet)
            PrintFormat("metabox: %s", text);
        return false;
    }
};

CMetaboxBridge Metabox;

#endif
