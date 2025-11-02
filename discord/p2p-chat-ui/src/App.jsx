import { useState, useCallback } from 'react'; // <-- Import useCallback
import LoginPage from './LoginPage';
import ChatPage from './ChatPage';
import SetupPage from './SetupPage';
import './App.css'; 

const AUTH_STORAGE_KEY = 'p2p_chat_auth';

function App() {
  const [auth, setAuth] = useState(() => {
    const storedAuth = localStorage.getItem(AUTH_STORAGE_KEY);
    try {
      return storedAuth ? JSON.parse(storedAuth) : null;
    } catch (e) {
      console.error("Failed to parse auth from localStorage", e);
      return null;
    }
  });

  // --- CHANGED: Wrap in useCallback ---
  const handleLoginSuccess = useCallback((userData) => {
    setAuth(userData);
    localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(userData));
  }, []); // Empty dependency array means this function is created only once

  // --- CHANGED: Wrap in useCallback ---
  const handleLogout = useCallback(() => {
    setAuth(null);
    localStorage.removeItem(AUTH_STORAGE_KEY);
  }, []); // Empty dependency array means this function is created only once

  // This is our simple "router"
  const renderPage = () => {
    if (!auth) {
      return <LoginPage onLoginSuccess={handleLoginSuccess} />;
    }
    
    if (auth.status === 'pending_setup') {
      return <SetupPage auth={auth} onSetupSuccess={handleLogout} />;
    }

    if (auth.status === 'active') {
      return <ChatPage auth={auth} onLogout={handleLogout} />;
    }

    return <LoginPage onLoginSuccess={handleLoginSuccess} />;
  };

  return (
    <>
      {renderPage()}
    </>
  );
}

export default App;
