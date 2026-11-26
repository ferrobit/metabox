#ifndef METABOX_DIRECT_MQH
#define METABOX_DIRECT_MQH

#include "bridge.mqh"

#import "metabox.dll"
int MetaboxEntry(uchar &data[],int size,int capacity);
#import

class CMetaboxDirect : public CMetaboxTransport
  {
public:
   int               capacity;

                     CMetaboxDirect(const int bytes=1048576) : capacity(bytes) {}

   virtual bool      Exchange(CMetaboxPacket &request,CMetaboxPacket &response)
     {
      if(request.size>capacity || ArrayResize(response.data,capacity)<capacity)
         return(false);
      ArrayCopy(response.data,request.data,0,0,request.size);
      int size=MetaboxEntry(response.data,request.size,capacity);
      return(size>0 && response.Load(size));
     }
  };

#endif
