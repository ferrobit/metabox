#ifndef METABOX_PACKET_MQH
#define METABOX_PACKET_MQH

class CMetaboxPacket {
public:
    uchar data[];
    int records[];
    int size;
    int count;
    int record;
    ushort kind;

    CMetaboxPacket() {
        Reset();
    }

    void Reset() {
        size = METABOX_HEADER_SIZE;
        count = 0;
        record = 0;
        kind = 0;
        Reserve(size);
    }

    void Reserve(const int need) {
        if (ArraySize(data) < need)
            ArrayResize(data, need, need);
    }

    template <typename T>
    void Put(const int offset, const T &value) {
        uchar bytes[];
        StructToCharArray(value, bytes);
        ArrayCopy(data, bytes, offset, 0, sizeof(value));
    }

    int Begin(const uint function, const uint sequence, const int status, const int fixed) {
        record = size;
        size = record + METABOX_RECORD_SIZE + fixed;
        Reserve(size);
        ArrayFill(data, record, size - record, 0);
        MetaboxRecord header;
        header.function = function;
        header.size = 0;
        header.sequence = sequence;
        header.status = status;
        Put(record, header);
        return record + METABOX_RECORD_SIZE;
    }

    void Text(MetaboxText &field, const string value) {
        uchar bytes[];
        int length = StringToCharArray(value, bytes, 0, WHOLE_ARRAY, CP_UTF8) - 1;
        if (length < 0)
            length = 0;
        field.offset = size - record;
        field.length = length;
        Reserve(size + length);
        if (length > 0)
            ArrayCopy(data, bytes, size, 0, length);
        size += length;
    }

    void End() {
        int end = (size + METABOX_ALIGNMENT - 1) & ~(METABOX_ALIGNMENT - 1);
        Reserve(end);
        if (end > size)
            ArrayFill(data, size, end - size, 0);
        size = end;
        MetaboxRecord header;
        CharArrayToStruct(header, data, record);
        header.size = size - record;
        Put(record, header);
        count++;
    }

    void Finish(const ushort value) {
        MetaboxHeader header;
        header.hash = METABOX_HASH;
        header.magic = METABOX_MAGIC;
        header.size = size;
        header.count = count;
        header.version = METABOX_VERSION;
        header.kind = value;
        Put(0, header);
        kind = value;
    }

    bool Load(const int length) {
        count = 0;
        kind = 0;
        if (length < METABOX_HEADER_SIZE || ArraySize(data) < length)
            return false;
        MetaboxHeader header;
        if (!CharArrayToStruct(header, data, 0))
            return false;
        if (header.magic != METABOX_MAGIC || header.version != METABOX_VERSION ||
            header.hash != METABOX_HASH || header.size != (uint)length ||
            header.size % METABOX_ALIGNMENT != 0)
            return false;
        ArrayResize(records, (int)header.count);
        int offset = METABOX_HEADER_SIZE;
        for (int index = 0; index < (int)header.count; index++) {
            if (length - offset < METABOX_RECORD_SIZE)
                return false;
            MetaboxRecord item;
            CharArrayToStruct(item, data, offset);
            if (item.size < METABOX_RECORD_SIZE || item.size % METABOX_ALIGNMENT != 0 ||
                item.size > (uint)(length - offset))
                return false;
            records[index] = offset;
            offset += (int)item.size;
        }
        if (offset != length)
            return false;
        size = length;
        count = (int)header.count;
        kind = header.kind;
        return true;
    }

    bool Header(const int index, MetaboxRecord &item) {
        if (index < 0 || index >= count)
            return false;
        return CharArrayToStruct(item, data, records[index]);
    }

    uint Function(const int index) {
        MetaboxRecord item;
        ZeroMemory(item);
        Header(index, item);
        return item.function;
    }

    uint Sequence(const int index) {
        MetaboxRecord item;
        ZeroMemory(item);
        Header(index, item);
        return item.sequence;
    }

    int Status(const int index) {
        MetaboxRecord item;
        ZeroMemory(item);
        Header(index, item);
        return item.status;
    }

    template <typename T>
    bool Get(const int index, T &value) {
        MetaboxRecord item;
        if (!Header(index, item) || item.size < (uint)(METABOX_RECORD_SIZE + sizeof(value)))
            return false;
        return CharArrayToStruct(value, data, records[index] + METABOX_RECORD_SIZE);
    }

    string String(const int index, const MetaboxText &text) {
        MetaboxRecord item;
        if (text.length == 0 || !Header(index, item) ||
            (ulong)text.offset + text.length > item.size)
            return "";
        return CharArrayToString(data, records[index] + (int)text.offset, (int)text.length,
                                 CP_UTF8);
    }
};

#endif
