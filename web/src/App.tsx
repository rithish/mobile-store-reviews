import { Navigate, Route, Routes } from 'react-router-dom';
import NavRail from './components/NavRail';
import Inbox from './screens/Inbox';
import Overview from './screens/Overview';
import Reports from './screens/Reports';
import Sources from './screens/Sources';
import Trends from './screens/Trends';

export default function App() {
  return (
    <div style={{ display: 'flex', height: '100vh', width: '100%', overflow: 'hidden' }}>
      <NavRail />
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column', minWidth: 0 }}>
        <Routes>
          <Route path="/" element={<Navigate to="/inbox" replace />} />
          <Route path="/inbox" element={<Inbox />} />
          <Route path="/overview" element={<Overview />} />
          <Route path="/trends" element={<Trends />} />
          <Route path="/reports" element={<Reports />} />
          <Route path="/sources" element={<Sources />} />
          <Route path="*" element={<Navigate to="/inbox" replace />} />
        </Routes>
      </div>
    </div>
  );
}
