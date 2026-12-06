// NOTE: metabox_udp.dll is the UDP link of the connector expert. A thread of the library waits in
// NOTE: the socket and answers the pings of metabox at once, so their time is the one of the
// NOTE: network, not of the timer of the expert. The thread calls no function of the terminal:
// NOTE: it passes the other datagrams of metabox to the expert, which waits for them in
// NOTE: MetaboxUdpExchange. Built by `make mql5dll`, the DLL lies next to the connector.
#define _WIN32_WINNT 0x0600
#include <winsock2.h>
#include <ws2tcpip.h>
#include <windows.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#define METABOX_LINKS 16
#define METABOX_DATAGRAM 65536
#define METABOX_DRAIN 1024
#define METABOX_STOP_WAIT 2000
#define METABOX_MAGIC_OFFSET 8
#define METABOX_SIZE_OFFSET 12
#define METABOX_KIND_OFFSET 22
#define METABOX_BUSY_OFFSET 36
#define METABOX_SIO_UDP_CONNRESET _WSAIOW(IOC_VENDOR, 12)
#define METABOX_EXPORT __declspec(dllexport)

struct metabox_link {
    SOCKET socket;
    struct sockaddr_in server;
    HMODULE module;
    HANDLE thread;
    HANDLE stop;
    HANDLE arrived;
    WSAEVENT readable;
    CRITICAL_SECTION lock;
    unsigned char *buffer;
    unsigned char *target;
    int capacity;
    int size;
    int started;
    int locked;
    uint32_t magic;
    int pingSize;
    uint16_t ping;
    uint16_t pong;
    int silence;
    volatile LONG64 seen;
    volatile LONG64 event;
    volatile LONG64 answered;
    volatile LONG busy;
};

static struct metabox_link *links[METABOX_LINKS];
static CRITICAL_SECTION table;

static uint16_t read16(const unsigned char *data) {
    uint16_t result;
    memcpy(&result, data, sizeof(result));
    return result;
}

static uint32_t read32(const unsigned char *data) {
    uint32_t result;
    memcpy(&result, data, sizeof(result));
    return result;
}

static int same(const struct sockaddr_in *source, const struct sockaddr_in *server) {
    return source->sin_family == AF_INET && source->sin_port == server->sin_port &&
           source->sin_addr.s_addr == server->sin_addr.s_addr;
}

// NOTE: A link is silent when the expert has not called the library for longer than its silence
// NOTE: and does not wait in an exchange: a hung or dead expert does not look alive to metabox.
static int silent(struct metabox_link *link) {
    return link->silence > 0 && link->busy == 0 &&
           GetTickCount64() - (ULONGLONG)link->seen > (ULONGLONG)link->silence;
}

// NOTE: busy gives the milliseconds the expert is in its current event, 0 between events.
static int32_t busy(struct metabox_link *link) {
    ULONGLONG start = (ULONGLONG)link->event;
    if (start == 0)
        return 0;
    ULONGLONG elapsed = GetTickCount64() - start;
    return elapsed > INT32_MAX ? INT32_MAX : (int32_t)elapsed;
}

// NOTE: The offsets are the fields of proxy.Header (magic, size and kind) and Status of the
// NOTE: record of the ping (the busy time of the pong, proxy.BusyOffset); the values come from the
// NOTE: expert, which has them from the generated wire.mqh.
static int answer(struct metabox_link *link, int size) {
    unsigned char *data = link->buffer;
    if (size != link->pingSize || read32(data + METABOX_MAGIC_OFFSET) != link->magic ||
        read32(data + METABOX_SIZE_OFFSET) != (uint32_t)size ||
        read16(data + METABOX_KIND_OFFSET) != link->ping)
        return 0;
    if (silent(link))
        return 1;
    int32_t time = busy(link);
    memcpy(data + METABOX_KIND_OFFSET, &link->pong, sizeof(link->pong));
    memcpy(data + METABOX_BUSY_OFFSET, &time, sizeof(time));
    if (sendto(link->socket, (const char *)data, size, 0, (const struct sockaddr *)&link->server,
               sizeof(link->server)) == size)
        InterlockedIncrement64(&link->answered);
    return 1;
}

// NOTE: A datagram nobody waits for is a late answer of an exchange that timed out: dropped.
static void deliver(struct metabox_link *link, int size) {
    EnterCriticalSection(&link->lock);
    if (link->target != NULL && link->size == 0) {
        if (size <= link->capacity) {
            memcpy(link->target, link->buffer, size);
            link->size = size;
        } else {
            link->size = -WSAEMSGSIZE;
        }
        SetEvent(link->arrived);
    }
    LeaveCriticalSection(&link->lock);
}

static void drain(struct metabox_link *link) {
    for (int index = 0; index < METABOX_DRAIN; index++) {
        struct sockaddr_in source;
        int length = sizeof(source);
        int size = recvfrom(link->socket, (char *)link->buffer, METABOX_DATAGRAM, 0,
                            (struct sockaddr *)&source, &length);
        if (size < 0 && WSAGetLastError() == WSAECONNRESET)
            continue;
        if (size < 0)
            return;
        if (same(&source, &link->server) && !answer(link, size))
            deliver(link, size);
    }
}

static DWORD WINAPI receive(void *parameter) {
    struct metabox_link *link = parameter;
    HANDLE events[2] = {link->stop, link->readable};
    while (WaitForMultipleObjects(2, events, FALSE, INFINITE) == WAIT_OBJECT_0 + 1) {
        WSANETWORKEVENTS network;
        WSAEnumNetworkEvents(link->socket, link->readable, &network);
        drain(link);
    }
    // NOTE: The thread holds a reference of the library and drops it as it ends: the terminal
    // NOTE: cannot unload the code of a thread that still runs.
    FreeLibraryAndExitThread(link->module, 0);
    return 0;
}

static void destroy(struct metabox_link *link) {
    if (link->socket != INVALID_SOCKET)
        closesocket(link->socket);
    if (link->readable != WSA_INVALID_EVENT)
        WSACloseEvent(link->readable);
    if (link->stop != NULL)
        CloseHandle(link->stop);
    if (link->arrived != NULL)
        CloseHandle(link->arrived);
    if (link->locked)
        DeleteCriticalSection(&link->lock);
    if (link->started)
        WSACleanup();
    free(link->buffer);
    free(link);
}

static struct metabox_link *find(int id) {
    struct metabox_link *result = NULL;
    EnterCriticalSection(&table);
    if (id > 0 && id <= METABOX_LINKS)
        result = links[id - 1];
    LeaveCriticalSection(&table);
    return result;
}

static int add(struct metabox_link *link) {
    int result = -WSAEMFILE;
    EnterCriticalSection(&table);
    for (int index = 0; index < METABOX_LINKS; index++) {
        if (links[index] == NULL) {
            links[index] = link;
            result = index + 1;
            break;
        }
    }
    LeaveCriticalSection(&table);
    return result;
}

static int prepare(struct metabox_link *link, unsigned short localPort, const wchar_t *host,
                   unsigned short port) {
    WSADATA data;
    if (WSAStartup(MAKEWORD(2, 2), &data) != 0)
        return -WSASYSNOTREADY;
    link->started = 1;
    InitializeCriticalSection(&link->lock);
    link->locked = 1;
    link->socket = socket(AF_INET, SOCK_DGRAM, IPPROTO_UDP);
    if (link->socket == INVALID_SOCKET)
        return -WSAGetLastError();
    BOOL reset = FALSE;
    DWORD returned = 0;
    WSAIoctl(link->socket, METABOX_SIO_UDP_CONNRESET, &reset, sizeof(reset), NULL, 0, &returned,
             NULL, NULL);
    struct sockaddr_in local = {0};
    local.sin_family = AF_INET;
    local.sin_port = htons(localPort);
    local.sin_addr.s_addr = htonl(INADDR_ANY);
    if (bind(link->socket, (const struct sockaddr *)&local, sizeof(local)) != 0)
        return -WSAGetLastError();
    link->server.sin_family = AF_INET;
    link->server.sin_port = htons(port);
    if (host == NULL || InetPtonW(AF_INET, host, &link->server.sin_addr) != 1)
        return -WSAEINVAL;
    link->buffer = malloc(METABOX_DATAGRAM);
    link->stop = CreateEventW(NULL, TRUE, FALSE, NULL);
    link->arrived = CreateEventW(NULL, TRUE, FALSE, NULL);
    link->readable = WSACreateEvent();
    if (link->buffer == NULL || link->stop == NULL || link->arrived == NULL ||
        link->readable == WSA_INVALID_EVENT)
        return -WSA_NOT_ENOUGH_MEMORY;
    if (WSAEventSelect(link->socket, link->readable, FD_READ) != 0)
        return -WSAGetLastError();
    if (!GetModuleHandleExW(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS, (LPCWSTR)(void *)receive,
                            &link->module))
        return -(int)GetLastError();
    link->thread = CreateThread(NULL, 0, receive, link, 0, NULL);
    if (link->thread == NULL) {
        FreeLibrary(link->module);
        return -(int)GetLastError();
    }
    return 0;
}

static void finish(struct metabox_link *link) {
    SetEvent(link->stop);
    // NOTE: A thread that does not end in time keeps its link: freeing it would break the thread.
    if (WaitForSingleObject(link->thread, METABOX_STOP_WAIT) != WAIT_OBJECT_0)
        return;
    CloseHandle(link->thread);
    destroy(link);
}

// NOTE: MetaboxUdpOpen binds localPort (0: any free port) and starts the thread of the link. It
// NOTE: gives the id of the link, or a Windows Sockets error code below zero. silence 0: the
// NOTE: thread answers the pings as long as the link is open.
METABOX_EXPORT int MetaboxUdpOpen(unsigned short localPort, const wchar_t *host,
                                  unsigned short port, unsigned int magic, int pingSize,
                                  unsigned short ping, unsigned short pong, int silence) {
    if (pingSize < METABOX_BUSY_OFFSET + 4 || pingSize > METABOX_DATAGRAM)
        return -WSAEINVAL;
    struct metabox_link *link = calloc(1, sizeof(*link));
    if (link == NULL)
        return -WSA_NOT_ENOUGH_MEMORY;
    link->socket = INVALID_SOCKET;
    link->readable = WSA_INVALID_EVENT;
    link->magic = magic;
    link->pingSize = pingSize;
    link->ping = ping;
    link->pong = pong;
    link->silence = silence;
    link->seen = (LONG64)GetTickCount64();
    int result = prepare(link, localPort, host, port);
    if (result != 0) {
        destroy(link);
        return result;
    } else if ((result = add(link)) < 0) {
        finish(link);
    }
    return result;
}

// NOTE: MetaboxUdpExchange sends a request to metabox and waits at most timeout milliseconds for
// NOTE: its answer. It gives the size of the answer, 0 after the timeout, or an error below zero.
METABOX_EXPORT int MetaboxUdpExchange(int id, const unsigned char *request, int size,
                                      unsigned char *response, int capacity, int timeout) {
    struct metabox_link *link = find(id);
    if (link == NULL)
        return -WSAENOTSOCK;
    InterlockedExchange64(&link->seen, (LONG64)GetTickCount64());
    InterlockedExchange(&link->busy, 1);
    EnterCriticalSection(&link->lock);
    link->target = response;
    link->capacity = capacity;
    link->size = 0;
    ResetEvent(link->arrived);
    LeaveCriticalSection(&link->lock);
    int result = 0;
    if (sendto(link->socket, (const char *)request, size, 0, (const struct sockaddr *)&link->server,
               sizeof(link->server)) != size)
        result = -WSAGetLastError();
    else
        WaitForSingleObject(link->arrived, timeout < 0 ? 0 : (DWORD)timeout);
    EnterCriticalSection(&link->lock);
    if (result == 0)
        result = link->size;
    link->target = NULL;
    link->size = 0;
    LeaveCriticalSection(&link->lock);
    InterlockedExchange64(&link->seen, (LONG64)GetTickCount64());
    InterlockedExchange(&link->busy, 0);
    return result;
}

// NOTE: MetaboxUdpBegin and MetaboxUdpEnd mark an event of the expert: the pongs tell how long it
// NOTE: is in the event, and every call tells the thread that the expert lives, see silent.
METABOX_EXPORT void MetaboxUdpBegin(int id) {
    struct metabox_link *link = find(id);
    if (link == NULL)
        return;
    LONG64 now = (LONG64)GetTickCount64();
    InterlockedExchange64(&link->seen, now);
    InterlockedExchange64(&link->event, now == 0 ? 1 : now);
}

METABOX_EXPORT void MetaboxUdpEnd(int id) {
    struct metabox_link *link = find(id);
    if (link == NULL)
        return;
    InterlockedExchange64(&link->event, 0);
    InterlockedExchange64(&link->seen, (LONG64)GetTickCount64());
}

METABOX_EXPORT long long MetaboxUdpAnswered(int id) {
    struct metabox_link *link = find(id);
    return link == NULL ? -1 : InterlockedCompareExchange64(&link->answered, 0, 0);
}

METABOX_EXPORT void MetaboxUdpClose(int id) {
    struct metabox_link *link = NULL;
    EnterCriticalSection(&table);
    if (id > 0 && id <= METABOX_LINKS) {
        link = links[id - 1];
        links[id - 1] = NULL;
    }
    LeaveCriticalSection(&table);
    if (link != NULL)
        finish(link);
}

BOOL WINAPI DllMain(HINSTANCE instance, DWORD reason, LPVOID reserved) {
    if (reason == DLL_PROCESS_ATTACH) {
        DisableThreadLibraryCalls(instance);
        InitializeCriticalSection(&table);
    } else if (reason == DLL_PROCESS_DETACH && reserved == NULL) {
        DeleteCriticalSection(&table);
    }
    return TRUE;
}
