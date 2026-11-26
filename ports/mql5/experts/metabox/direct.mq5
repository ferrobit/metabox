#property version "1.00"

#include <metabox/direct.mqh>
#include <metabox/expert.mqh>

input int InpCapacity=1048576;

int OnInit(void)
  {
   Metabox.SetTransport(new CMetaboxDirect(InpCapacity));
   return(MetaboxOnInit());
  }
