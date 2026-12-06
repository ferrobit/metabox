#property version "1.00"
#property description "metabox connector: the symbols of the Market Watch and their ticks over UDP"

#include <metabox/remote.mqh>
#include <metabox/events.mqh>

input string InpServer = "127.0.0.1";
input ushort InpServerPort = 8900;
input ushort InpLocalPort = 0;
input int InpTimeout = 5000;
input int InpTimer = 250;
input int InpRetry = 2000;

bool connected = false;
ulong retry = 0;

// NOTE: The connector lives as long as the chart does: when metabox does not answer, events wait
// NOTE: for InpRetry milliseconds and the journal gets one line, not one line per event.
void Report(const bool answered) {
    if (answered && !connected)
        PrintFormat("metabox: connected to %s:%u", InpServer, InpServerPort);
    else if (!answered && (connected || retry == 0))
        PrintFormat("metabox: no answer from %s:%u, the connector waits for metabox", InpServer,
                    InpServerPort);
    connected = answered;
    retry = answered ? 0 : GetTickCount64() + InpRetry;
}

bool Ready() {
    return connected || GetTickCount64() >= retry;
}

int OnInit() {
    CMetaboxRemote *remote = new CMetaboxRemote();
    if (!remote.Open(InpLocalPort, InpServer, InpServerPort, InpTimeout)) {
        delete remote;
        return INIT_FAILED;
    }
    Metabox.SetTransport(remote);
    Metabox.quiet = true;
    if (InpTimer > 0)
        EventSetMillisecondTimer(InpTimer);
    int failures = Metabox.failures;
    MetaboxOnInit();
    Report(Metabox.failures == failures);
    return INIT_SUCCEEDED;
}

void OnDeinit(const int reason) {
    EventKillTimer();
    if (connected)
        MetaboxOnDeinit(reason);
    Metabox.SetTransport(NULL);
}

void OnTick() {
    if (!Ready())
        return;
    int failures = Metabox.failures;
    MetaboxOnTick();
    Report(Metabox.failures == failures);
}

void OnTimer() {
    if (!Ready())
        return;
    int failures = Metabox.failures;
    MetaboxOnTimer();
    Report(Metabox.failures == failures);
}
