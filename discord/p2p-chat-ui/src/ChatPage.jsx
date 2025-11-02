// src/ChatPage.jsx
import { useState, useRef, useEffect } from 'react';
import './App.css';
import './AdminPanel.css';
import './ChatPage.css';
import FooterUserProfile from './FooterUserProfile';

// --- Make sure these are still correct! ---
const API_URL = 'http://172.27.244.70:8080';
const WS_URL = 'ws://172.27.244.70:8080/ws';
const STUN_SERVER = 'stun:stun.l.google.com:19302';

// --- AdminPanel & ProfilePanel (Unchanged) ---
function AdminPanel({ auth }) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const handleInvite = async (e) => {
    e.preventDefault(); setError(''); setMessage('');
    try {
      const response = await fetch(`${API_URL}/admin/create-user`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${auth.token}` },
        body: JSON.stringify({ username, password }),
      });
      const data = await response.json();
      if (!response.ok) throw new Error(data.message || data);
      setMessage(`User '${data.username}' created!`);
      setUsername(''); setPassword('');
    } catch (err) { setError(err.message); }
  };

  return (
    <div className="admin-panel panel-box">
      <h3>Admin Panel</h3>
      <form onSubmit={handleInvite}>
        <p>Invite a new user (set temp credentials):</p>
        {error && <div className="form-error">{error}</div>}
        {message && <div className="form-success">{message}</div>}
        <input type="text" placeholder="New Username" value={username} onChange={(e) => setUsername(e.target.value)} />
        <input type="password" placeholder="New Password" value={password} onChange={(e) => setPassword(e.target.value)} />
        <button type="submit">Create User</button>
      </form>
    </div>
  );
}

function ProfilePanel({ auth, onLogout }) {
  const [currentPassword, setCurrentPassword] = useState('');
  const [newUsername, setNewUsername] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const handleUpdate = async (e) => {
    e.preventDefault(); setError(''); setMessage('');
    try {
      const response = await fetch(`${API_URL}/user/update-profile`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${auth.token}` },
        body: JSON.stringify({ currentPassword, newUsername: newUsername || auth.username, newPassword }),
      });
      const data = await response.json();
      if (!response.ok) throw new Error(data.message || data);
      setMessage(data.message);
      setCurrentPassword(''); setNewUsername(''); setNewPassword('');
      if (newPassword || newUsername !== auth.username) {
        setTimeout(onLogout, 3000);
      }
    } catch (err) { setError(err.message); }
  };

  return (
    <div className="profile-panel panel-box">
      <h3>My Profile</h3>
      <form onSubmit={handleUpdate}>
        <p>Change your username or password.</p>
        {error && <div className="form-error">{error}</div>}
        {message && <div className="form-success">{message}</div>}
        <input type="password" placeholder="* Current Password (Required)" value={currentPassword} onChange={(e) => setCurrentPassword(e.target.value)} required />
        <input type="text" placeholder={`New Username (Current: ${auth.username})`} value={newUsername} onChange={(e) => setNewUsername(e.target.value)} />
        <input type="password" placeholder="New Password (Optional)" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} />
        <button type="submit">Update Profile</button>
      </form>
      <button onClick={onLogout} className="logout-button">
        Logout
      </button>
    </div>
  );
}

// --- UserListPanel (CHANGED: removed 'panel-box' class) ---
function UserListPanel({ users, selfID, onStartChat }) {
  return (
    <div className="user-list-panel"> {/* <-- 'panel-box' class removed */}
      <h3>Online Users</h3>
      <ul className="user-list">
        {users.length <= 1 && <li className="user-list-item empty">No one else is online.</li>}
        {users.map(user => {
          if (user.userID === selfID) return null;
          return (
            <li key={user.userID} className="user-list-item">
              <span>{user.username}</span>
              <button onClick={() => onStartChat(user.userID)} className="chat-button">
                Chat
              </button>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

// --- GlobalChatPanel component is DELETED ---


// --- Main ChatPage Component ---
function ChatPage({ auth, onLogout }) {
  const [messages, setMessages] = useState([]);
  const [inputValue, setInputValue] = useState('');
  
  // --- globalMessages state is DELETED ---

  const [wsStatus, setWsStatus] = useState('Connecting...');
  const [p2pStatus, setP2pStatus] = useState('Not Connected');
  const [showSettings, setShowSettings] = useState(false);
  const [onlineUsers, setOnlineUsers] = useState([]);
  const [p2pTargetID, setP2pTargetID] = useState(null); 

  const ws = useRef(null);
  const pc = useRef(null);
  const dc = useRef(null);
  
  const closeP2P = () => { /* ... (Same as before) ... */ };
  const addMessage = (author, message) => { /* ... (Same as before) ... */ };
  
  // --- addGlobalMessage function is DELETED ---

  const setupDataChannel = () => { /* ... (Same as before) ... */ };
  const sendSignal = (message) => { /* ... (Same as before) ... */ };
  const createPeerConnection = (targetUserID) => { /* ... (Same as before) ... */ };

  // --- useEffect (Main WebSocket Logic) ---
  useEffect(() => {
    const { token } = auth;
    if (!token) { /* ... */ }
    ws.current = new WebSocket(`${WS_URL}?token=${token}`);
    ws.current.onopen = () => { setWsStatus('Connected'); };
    ws.current.onclose = () => {
      setWsStatus('Disconnected');
      addMessage('System', 'Disconnected from signaling server.');
    };
    ws.current.onerror = (err) => {
      console.error('WebSocket Error: ', err);
      addMessage('System', 'WebSocket error. Check console.');
    };

    // --- CHANGED: ws.current.onmessage handler simplified ---
    ws.current.onmessage = (e) => {
      const data = JSON.parse(e.data);
      switch (data.type) {
        case 'user_list':
          setOnlineUsers(data.users || []);
          break;
        case 'offer':
          handleOffer(data.offer, data.sender);
          break;
        case 'answer':
          handleAnswer(data.answer);
          break;
        case 'ice':
          handleIceCandidate(data.candidate);
          break;
        // --- 'new_global_message' case is DELETED ---
        default:
          console.warn("Unknown message type:", data.type);
      }
    };
    
    const handleOffer = async (offer, senderID) => { /* ... (Same as before) ... */ };
    const handleAnswer = async (answer) => { /* ... (Same as before) ... */ };
    const handleIceCandidate = async (candidate) => { /* ... (Same as before) ... */ };
    return () => { /* ... (cleanup is unchanged) ... */ };
  }, [auth, onLogout]);

  const handleStartChat = async (targetUserID) => { /* ... (Same as before) ... */ };
  const handleSendMessage = (e) => { /* ... (Same as before) ... */ };

  // --- Main Render Layout ---
  return (
    <div className="App">
      {/* Col 1: Server List (Placeholder) */}
      <div className="placeholder-col-1">
      </div>

      {/* Col 2: Channel List */}
      <div className="sidebar-container left">
        {/* --- GlobalChatPanel is DELETED from here --- */}
        <p style={{color: "var(--grey)", fontSize: "0.9rem"}}>Servers / Channels will go here.</p>
      </div>

      {/* Col 3: Main Chat Panel (P2P) */}
      <div className="chat-container">
        <div className="chat-log">
          {messages.map((msg, index) => (
            <div 
              key={index} 
              className={`message ${msg.author.toLowerCase() === auth.username.toLowerCase() ? 'me' : 'peer'}`}
            >
              <b>{msg.author === auth.username ? 'Me' : msg.author}:</b> {msg.message}
            </div>
          ))}
        </div>
        
        <div className="controls">
          {p2pStatus === 'Connected' ? (
            <button onClick={closeP2P} className="hangup-button">
              End Chat
            </button>
          ) : (
            <p>Select a user from the right to start a private chat.</p>
          )}
        </div>

        <form className="chat-form" onSubmit={handleSendMessage}>
          <input
            type="text"
            value={inputValue}
            onChange={(e) => setInputValue(e.target.value)}
            placeholder="Type a private message..."
            disabled={p2pStatus !== 'Connected'}
          />
          <button type="submit" disabled={p2pStatus !== 'Connected'}>
            Send
          </button>
        </form>
      </div>
      
      {/* --- CHANGED: Col 4 now holds the UserListPanel --- */}
      <div className="member-list-container">
        <UserListPanel 
          users={onlineUsers} 
          selfID={auth.userID} 
          onStartChat={handleStartChat}
        />
      </div>
      
      {/* Settings Panel (This slides in *over* Col 4) */}
      <div className={`sidebar-container right ${showSettings ? 'show' : ''}`}>
        <button onClick={() => setShowSettings(false)} className="close-button">
          &times; Close
        </button>
        <ProfilePanel auth={auth} onLogout={onLogout} />
        {auth.role === 'admin' && <AdminPanel auth={auth} />}
      </div>

      {/* Footer Row (Our new component) */}
      <div className="footer-container">
        <FooterUserProfile auth={auth} onSettingsClick={() => setShowSettings(true)} />
      </div>
    </div>
  );
}

export default ChatPage;
