#ifndef METABOX_TICKS_MQH
#define METABOX_TICKS_MQH

#include "timeseries.mqh"

// NOTE: The ticks of the last CopyTicks or CopyTicksRange stay here until the next one: the
// NOTE: expert takes them part by part (METABOX_COPY_TICKS_NEXT), every part with the error of
// NOTE: the request.
MqlTick MetaboxTicks[];
int MetaboxTicksCopied = 0;
int MetaboxTicksStatus = 0;

void MetaboxPutTicks(CMetaboxPacket &packet, MetaboxText &field, const int first, const int count) {
    int length = count * sizeof(MetaboxTick);
    field.offset = (uint)(packet.size - packet.record);
    field.length = (uint)length;
    packet.Reserve(packet.size + length);
    MetaboxTick item;
    for (int index = 0; index < count; index++) {
        ZeroMemory(item);
        MetaboxStoreTick(packet, item, MetaboxTicks[first + index]);
        packet.Put(packet.size, item);
        packet.size += sizeof(MetaboxTick);
    }
}

bool MetaboxSendTicks(CMetaboxPacket &incoming, const int index, CMetaboxPacket &outgoing,
                      const uint function, const uint offset, const uint limit) {
    int available = ArraySize(MetaboxTicks);
    if (available > MetaboxTicksCopied)
        available = MetaboxTicksCopied > 0 ? MetaboxTicksCopied : 0;
    int first = offset < (uint)available ? (int)offset : available;
    int count = available - first;
    if ((uint)count > limit)
        count = (int)limit;
    MetaboxCopyTicksResponse reply;
    ZeroMemory(reply);
    int fixed =
        outgoing.Begin(function, incoming.Sequence(index), MetaboxTicksStatus, sizeof(reply));
    MetaboxPutTicks(outgoing, reply.ticks, first, count);
    reply.returned = MetaboxTicksCopied;
    outgoing.Put(fixed, reply);
    outgoing.End();
    if (first + count >= available)
        ArrayFree(MetaboxTicks);
    return true;
}

bool MetaboxCallCopyTicks(CMetaboxPacket &incoming, const int index, CMetaboxPacket &outgoing) {
    MetaboxCopyTicksRequest call;
    if (!incoming.Get(index, call))
        return false;
    string local_symbol = incoming.String(index, call.symbol);
    ArrayFree(MetaboxTicks);
    MetaboxTicksCopied = CopyTicks(local_symbol, MetaboxTicks, call.flags, call.from, call.count);
    MetaboxTicksStatus = GetLastError();
    return MetaboxSendTicks(incoming, index, outgoing, METABOX_COPY_TICKS, 0, call.limit);
}

bool MetaboxCallCopyTicksRange(CMetaboxPacket &incoming, const int index,
                               CMetaboxPacket &outgoing) {
    MetaboxCopyTicksRangeRequest call;
    if (!incoming.Get(index, call))
        return false;
    string local_symbol = incoming.String(index, call.symbol);
    ArrayFree(MetaboxTicks);
    MetaboxTicksCopied = CopyTicksRange(local_symbol, MetaboxTicks, call.flags, call.from, call.to);
    MetaboxTicksStatus = GetLastError();
    return MetaboxSendTicks(incoming, index, outgoing, METABOX_COPY_TICKS_RANGE, 0, call.limit);
}

bool MetaboxCallCopyTicksNext(CMetaboxPacket &incoming, const int index, CMetaboxPacket &outgoing) {
    MetaboxCopyTicksNextRequest call;
    if (!incoming.Get(index, call))
        return false;
    return MetaboxSendTicks(incoming, index, outgoing, METABOX_COPY_TICKS_NEXT, call.offset,
                            call.limit);
}

#endif
