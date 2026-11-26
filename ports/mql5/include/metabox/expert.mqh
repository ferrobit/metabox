#ifndef METABOX_EXPERT_MQH
#define METABOX_EXPERT_MQH

#include "events.mqh"

void OnDeinit(const int reason) {
    MetaboxOnDeinit(reason);
    Metabox.SetTransport(NULL);
}

void OnTick() {
    MetaboxOnTick();
}

void OnTimer() {
    MetaboxOnTimer();
}

void OnTrade() {
    MetaboxOnTrade();
}

void OnTradeTransaction(const MqlTradeTransaction &trans, const MqlTradeRequest &request,
                        const MqlTradeResult &result) {
    MetaboxOnTradeTransaction(trans, request, result);
}

void OnChartEvent(const int id, const long &lparam, const double &dparam, const string &sparam) {
    MetaboxOnChartEvent(id, lparam, dparam, sparam);
}

void OnBookEvent(const string &symbol) {
    MetaboxOnBookEvent(symbol);
}

double OnTester() {
    return MetaboxOnTester();
}

#endif
