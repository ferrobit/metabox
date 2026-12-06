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
input int InpSilence = 5000;

bool connected = false;
ulong retry = 0;
CMetaboxRemote *link = NULL;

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
    if (!remote.Open(InpLocalPort, InpServer, InpServerPort, InpTimeout,
                     InpTimer > 0 ? InpSilence : 0)) {
        delete remote;
        return INIT_FAILED;
    }
    Metabox.SetTransport(remote);
    Metabox.quiet = true;
    link = remote;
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
    link = NULL;
    Metabox.SetTransport(NULL);
}

// NOTE: The thread of the link answers the pings of metabox at once and tells how long the
// NOTE: connector is in its current event; Begin and End mark the events, also while the connector
// NOTE: waits after a failure. Silent for InpSilence milliseconds (no timer, no ticks), the
// NOTE: connector leaves the pings unanswered.
void Begin() {
    if (CheckPointer(link) != POINTER_INVALID)
        link.Begin();
}

void End() {
    if (CheckPointer(link) != POINTER_INVALID)
        link.End();
}

void OnTick() {
    Begin();
    if (Ready()) {
        int failures = Metabox.failures;
        MetaboxOnTick();
        Report(Metabox.failures == failures);
    }
    End();
}

void OnTimer() {
    Begin();
    if (Ready()) {
        int failures = Metabox.failures;
        MetaboxOnTimer();
        Report(Metabox.failures == failures);
    }
    End();
}
