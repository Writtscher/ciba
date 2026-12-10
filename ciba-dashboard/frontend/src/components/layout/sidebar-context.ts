import { createContext, useContext } from 'react';

type SidebarContextValue = { close: () => void };

export const SidebarContext = createContext<SidebarContextValue | null>(null);

export function useSidebar(): SidebarContextValue {
  const context = useContext(SidebarContext);
  if (context === null) {
    throw new Error('useSidebar must be used inside <Sidebar>');
  }
  return context;
}
