"use client"
import { useEffect, useState } from "react"
import {useSearchParams} from "next/navigation";

export default function Home() {
  const searchParams = useSearchParams();
  const userId = searchParams.get('userId');
  const [socket, setSocket] = useState(null);
  const [message, setMessage] = useState("");


  console.log('user', userId)

  useEffect(() => {
      if(userId){
        const ws = new WebSocket(`ws://localhost:8080/ws?userId=${userId}`)
        ws.onopen = () => {
          console.log("Connected to WebSocket");
        };

        ws.onmessage = (event) => {
          try {
            const data = JSON.parse(event.data);
            console.log("Received message:", data);
          } catch (e) {
            console.log("Received raw message:", event.data);
          }
        };

        setSocket(ws);

        return () => {
          ws.close();
        }
      }
  }, [userId])

  const sendMessage = () => {
    if (socket && message) {
      const payload = {
        type: "chat",
        payload: {
          clientMessageID: crypto.randomUUID(),
          conversationID: "general-chat",
          senderID: userId,
          receiverID: userId == "123" ? "234" : "123",
          content: message
        }
      };
      
      console.log("Sending:", payload);
      socket.send(JSON.stringify(payload));
      setMessage("");
    } else {
      alert("Please enter a receiver ID and a message");
    }
  };

  return (
    <main className="container" style={{ padding: '2rem' }}>
      <h1>WhatsApp Mini</h1>
      <p>Welcome to WhatsApp Mini</p>

      <div style={{ marginTop: '20px' }}>
        
        <input 
          type="text" 
          value={message}
          onChange={(e) => setMessage(e.target.value)}
          placeholder="Type a message..."
          style={{ padding: '8px', marginRight: '10px', color: 'black' }}
        />
        <button 
          onClick={sendMessage}
          style={{ padding: '8px 16px', background: '#0070f3', color: 'white', border: 'none', borderRadius: '4px', cursor: 'pointer' }}
        >
          Send
        </button>
      </div>
    </main>
  )
}

