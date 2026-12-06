import { useEffect, useState } from 'react';
import { Login } from './pages/Login';
import { Shopping } from './pages/Shopping';
import { api, User } from './services/api';

export function App() {
  const [user, setUser] = useState<User | null>(null);
  const [checkingAuth, setCheckingAuth] = useState(true);

  useEffect(() => {
    api
      .getMe()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setCheckingAuth(false));
  }, []);

  if (checkingAuth) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-slate-50 text-sm text-slate-500">
        Loading...
      </div>
    );
  }

  if (!user) {
    return <Login onSuccess={setUser} />;
  }

  return <Shopping user={user} onLogout={() => setUser(null)} />;
}

export default App;
