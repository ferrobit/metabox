#ifndef METABOX_BRIDGE_MQH
#define METABOX_BRIDGE_MQH

#include "wire.mqh"

class CMetaboxTransport
  {
public:
   virtual          ~CMetaboxTransport(void) {}
   virtual bool      Exchange(CMetaboxPacket &request,CMetaboxPacket &response) { return(false); }
  };

class CMetaboxBridge
  {
public:
   CMetaboxPacket    input;
   CMetaboxPacket    output;
   CMetaboxTransport *transport;
   int               status;
   int               failures;

                     CMetaboxBridge(void) : transport(NULL), status(0), failures(0) {}
                    ~CMetaboxBridge(void) { SetTransport(NULL); }

   void              SetTransport(CMetaboxTransport *value)
     {
      if(CheckPointer(transport)==POINTER_DYNAMIC)
         delete transport;
      transport=value;
     }

   int               BeginEvent(const uint function,const int fixed)
     {
      output.Reset();
      return(output.Begin(function,0,0,fixed));
     }

   bool              Run(MetaboxReturn &result)
     {
      output.End();
      output.Finish(METABOX_KIND_EVENT);
      if(CheckPointer(transport)==POINTER_INVALID)
         return(Fail("transport is not set"));
      while(true)
        {
         if(!transport.Exchange(output,input))
            return(Fail("failed to exchange packet"));
         ushort kind=input.kind;
         output.Reset();
         for(int index=0; index<input.count; index++)
           {
            uint function=input.Function(index);
            if(function==METABOX_RETURN)
              {
               status=input.Status(index);
               input.Get(index,result);
              }
            else if(!MetaboxExecute(input,index,output))
              {
               failures++;
               PrintFormat("metabox: failed to execute function %u",function);
               output.Begin(function,input.Sequence(index),ERR_INTERNAL_ERROR,0);
               output.End();
              }
           }
         if(kind==METABOX_KIND_DONE)
            return(true);
         if(kind!=METABOX_KIND_CALLS)
            return(Fail("unexpected packet kind"));
         output.Finish(METABOX_KIND_RESULTS);
        }
      return(false);
     }

   bool              Fail(const string text)
     {
      failures++;
      PrintFormat("metabox: %s",text);
      return(false);
     }
  };

CMetaboxBridge Metabox;

#endif
