// NOTE: The expert of the stand udpcheck: it loads metabox_udp.dll as the connector does and runs
// NOTE: the steps the stand checks, one line on the standard output per step.
#include <windows.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef int (*OpenFunc)(unsigned short, const wchar_t *, unsigned short, unsigned int, int,
                        unsigned short, unsigned short, int);
typedef int (*ExchangeFunc)(int, const unsigned char *, int, unsigned char *, int, int);
typedef void (*MarkFunc)(int);
typedef long long (*AnsweredFunc)(int);
typedef void (*CloseFunc)(int);

static ExchangeFunc exchangeFunc;
static unsigned char response[65536];

static void say(const char *text) {
    printf("%s\n", text);
    fflush(stdout);
}

static int exchange(int link, const char *request, int timeout, const char *expected) {
    int size = exchangeFunc(link, (const unsigned char *)request, (int)strlen(request), response,
                            (int)sizeof(response), timeout);
    if (expected == NULL)
        return size == 0;
    return size == (int)strlen(expected) && memcmp(response, expected, size) == 0;
}

static MarkFunc beginFunc;
static MarkFunc endFunc;

// NOTE: idle sleeps between events of a timer as the connector does; without events it is silent.
static void idle(int events, int link, int duration, int period) {
    for (int elapsed = 0; elapsed < duration; elapsed += period) {
        if (events) {
            beginFunc(link);
            endFunc(link);
        }
        Sleep(period);
    }
}

int main(int count, char **arguments) {
    if (count != 8) {
        say("usage: expert <port> <magic> <ping size> <ping> <pong> <silence> <idle>");
        return 2;
    }
    unsigned short port = (unsigned short)atoi(arguments[1]);
    unsigned int magic = (unsigned int)strtoul(arguments[2], NULL, 0);
    int pingSize = atoi(arguments[3]), silence = atoi(arguments[6]), duration = atoi(arguments[7]);
    unsigned short ping = (unsigned short)atoi(arguments[4]);
    unsigned short pong = (unsigned short)atoi(arguments[5]);
    HMODULE library = LoadLibraryW(L"metabox_udp.dll");
    if (library == NULL) {
        printf("failed to load metabox_udp.dll (%lu)\n", GetLastError());
        return 2;
    }
    OpenFunc openFunc = (OpenFunc)(void *)GetProcAddress(library, "MetaboxUdpOpen");
    exchangeFunc = (ExchangeFunc)(void *)GetProcAddress(library, "MetaboxUdpExchange");
    beginFunc = (MarkFunc)(void *)GetProcAddress(library, "MetaboxUdpBegin");
    endFunc = (MarkFunc)(void *)GetProcAddress(library, "MetaboxUdpEnd");
    AnsweredFunc answeredFunc = (AnsweredFunc)(void *)GetProcAddress(library, "MetaboxUdpAnswered");
    CloseFunc closeFunc = (CloseFunc)(void *)GetProcAddress(library, "MetaboxUdpClose");
    if (!openFunc || !exchangeFunc || !beginFunc || !endFunc || !answeredFunc || !closeFunc) {
        say("missing functions in metabox_udp.dll");
        return 2;
    }
    int link = openFunc(0, L"127.0.0.1", port, magic, pingSize, ping, pong, silence);
    if (link <= 0) {
        printf("failed to open link (%d)\n", -link);
        return 2;
    }
    say(exchange(link, "hello", 2000, "world") ? "step exchange ok" : "step exchange FAIL");
    say("step idle");
    idle(1, link, duration, 250);
    say("step busy");
    beginFunc(link);
    int slow = exchange(link, "slow", 3000, "slow done");
    endFunc(link);
    say(slow ? "step busy ok" : "step busy FAIL");
    say("step silent");
    idle(0, link, silence * 2 + 500, 250);
    say("step late");
    int late = exchange(link, "late", 300, NULL);
    Sleep(600);
    int next = exchange(link, "hello", 2000, "world");
    say(late && next ? "step late ok" : "step late FAIL");
    printf("answered %lld\n", answeredFunc(link));
    closeFunc(link);
    say("step closed");
    FreeLibrary(library);
    idle(0, link, 1000, 250);
    say("step end");
    return 0;
}
