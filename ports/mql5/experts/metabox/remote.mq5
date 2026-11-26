#property version "1.00"

#include <metabox/remote.mqh>
#include <metabox/expert.mqh>

input string InpServer = "127.0.0.1";
input ushort InpServerPort = 7400;
input ushort InpLocalPort = 7401;
input int InpTimeout = 5000;

int OnInit() {
    CMetaboxRemote *remote = new CMetaboxRemote();
    if (!remote.Open(InpLocalPort, InpServer, InpServerPort, InpTimeout)) {
        delete remote;
        return INIT_FAILED;
    }
    Metabox.SetTransport(remote);
    return MetaboxOnInit();
}
