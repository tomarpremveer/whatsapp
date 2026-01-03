// client -> Server
{
    type: "send_message",
    payload: {
        to: "",
        content:"",
        clientMessageId: "",
        "conversationId": "uuid",
    }
}

//server -> client
{   
    type: "message",
    payload: {
        from: "",
        to: "",
        content:"",
        timestamp:"",
        messageId: "",
        "conversationId": "uuid",
        "clientMessageId": "uuid",
    }
}


//Server -> client

{
    type: "message_ack",
    payload: {
        timestamp: "",
        messageId: "",
        clientMessageId: ""
    }
}

//server -> client 
{
    type: 'error',
    "payload": {
    "code": "INVALID_PAYLOAD | UNAUTHORIZED | INTERNAL_ERROR",
    "message": "human readable",
    "clientMessageId": "uuid (optional)"
  }
}


{
  "type": "typing",
  "payload": {
    "conversationId": "uuid",
    "isTyping": true
  }
}

