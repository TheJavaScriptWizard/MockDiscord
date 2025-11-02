import React from 'react';
import './FooterUserProfile.css';

// We'll use emojis for the icons for now
const MuteIcon = () => <span>🎤</span>;
const DeafenIcon = () => <span>🎧</span>;
const SettingsIcon = () => <span>⚙️</span>;

function FooterUserProfile({ auth, onSettingsClick }) {
  // We'll add a placeholder status indicator
  const status = 'online'; 

  return (
    <div className="footer-user-profile">
      <div className="avatar-wrapper">
        <div className="avatar-placeholder"></div>
        <div className={`status-dot ${status}`}></div>
      </div>
      <div className="user-info">
        <span className="username">{auth.username}</span>
        <span className="user-id">#{auth.userID.substring(0, 6)}...</span>
      </div>
      <div className="user-controls">
        <button className="icon-button"><MuteIcon /></button>
        <button className="icon-button"><DeafenIcon /></button>
        <button className="icon-button" onClick={onSettingsClick}>
          <SettingsIcon />
        </button>
      </div>
    </div>
  );
}

export default FooterUserProfile;
