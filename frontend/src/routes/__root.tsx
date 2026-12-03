import { ModeToggle } from "@/components/mode-toggle";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarTrigger,
} from "@/components/ui/sidebar";
import { TooltipProvider } from "@/components/ui/tooltip";
import {
  decodeAccessToken,
  getAccessToken,
  loadWorkspaces,
  refreshAccess,
  useActiveProject,
  useAuth,
  useAuthStore,
} from "@/stores";
import {
  createRootRoute,
  Link,
  Outlet,
  redirect,
  useLocation,
} from "@tanstack/react-router";
import {
  Box,
  Building2,
  Calculator,
  FolderKanban,
  Layers,
  LogOut,
  MapPin,
  Receipt,
  Tag,
  Tags,
  User as UserIcon,
} from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

const nav = [
  {
    group: "Pemantauan",
    items: [{ to: "/projects", label: "Proyek", icon: FolderKanban }],
  },
  {
    group: "Estimasi Biaya",
    items: [
      { to: "/unit-prices", label: "Harga Satuan", icon: Tag },
      { to: "/ahsp", label: "AHSP", icon: Calculator },
      { to: "/volume", label: "Volume Take-off", icon: Box },
      { to: "/rab", label: "RAB", icon: Receipt },
    ],
  },
  {
    group: "Data Master",
    items: [
      { to: "/groups", label: "Grup Pekerjaan", icon: Layers },
      {
        to: "/unit-prices/categories",
        label: "Kategori Harga Satuan",
        icon: Tags,
      },
      { to: "/project-sections", label: "Bagian Proyek", icon: Building2 },
      { to: "/project-plants", label: "Plant Proyek", icon: MapPin },
    ],
  },
] as const;

export const Route = createRootRoute({
  beforeLoad: async ({ location }) => {
    const isAuthPage =
      location.pathname === "/auth" || location.pathname === "/login";

    let user = decodeAccessToken(getAccessToken());
    if (!user) {
      await refreshAccess();
      user = decodeAccessToken(getAccessToken());
    }
    useAuthStore.getState().setSession(user);
    if (user && useAuthStore.getState().workspaces.length === 0) {
      try {
        await loadWorkspaces();
      } catch {
        // The shell still renders; workspace-scoped requests will surface errors.
      }
    }

    if (!user && !isAuthPage) {
      throw redirect({ to: "/auth", replace: true });
    }
    if (user && isAuthPage) {
      throw redirect({ to: "/projects", replace: true });
    }
  },
  component: Shell,
});

function Shell() {
  const { user, logout, isAdmin, isSuperAdmin, workspaceId, workspaces } = useAuth();
  const queryClient = useQueryClient();
  const activeProject = useActiveProject();
  const location = useLocation();
  const [isLogoutOpen, setLogoutOpen] = useState(false);

  const isAuthPage =
    location.pathname === "/auth" || location.pathname === "/login";

  if (isAuthPage) {
    return <Outlet />;
  }

  if (!user) {
    return null;
  }

  return (
    <TooltipProvider>
      <SidebarProvider defaultOpen>
        <Sidebar variant="inset">
          <SidebarHeader>
            <Link
              to="/projects"
              className="flex items-center gap-2 font-bold tracking-tight text-lg text-foreground"
            >
              <span>Pemantauan Proyek</span>
            </Link>
          </SidebarHeader>

          <SidebarContent>
            {nav.map((section) => (
              <SidebarGroup key={section.group}>
                <SidebarGroupLabel>{section.group}</SidebarGroupLabel>
                <SidebarGroupContent>
                  <SidebarMenu>
                    {section.items.map((item) => {
                      const Icon = item.icon;
                      const isActive = location.pathname === item.to;
                      return (
                        <SidebarMenuItem key={item.to}>
                          <SidebarMenuButton
                            isActive={isActive}
                            render={<Link to={item.to} />}
                          >
                            <Icon />
                            <span>{item.label}</span>
                          </SidebarMenuButton>
                        </SidebarMenuItem>
                      );
                    })}
                  </SidebarMenu>
                </SidebarGroupContent>
              </SidebarGroup>
            ))}
            {isAdmin && (
              <SidebarGroup>
                <SidebarGroupLabel>Pengaturan</SidebarGroupLabel>
                <SidebarGroupContent>
                  <SidebarMenu>
                    {isAdmin && (
                      <SidebarMenuItem>
                        <SidebarMenuButton
                          isActive={location.pathname.startsWith("/workspaces")}
                          render={<Link to="/workspaces" />}
                        >
                          <Building2 />
                          <span>Workspace</span>
                        </SidebarMenuButton>
                      </SidebarMenuItem>
                    )}
                    {isSuperAdmin && (
                      <SidebarMenuItem>
                        <SidebarMenuButton
                          isActive={location.pathname === "/users"}
                          render={<Link to="/users" />}
                        >
                          <UserIcon />
                          <span>Pengguna</span>
                        </SidebarMenuButton>
                      </SidebarMenuItem>
                    )}
                  </SidebarMenu>
                </SidebarGroupContent>
              </SidebarGroup>
            )}
          </SidebarContent>

          <SidebarFooter>
            <SidebarMenu>
              <SidebarMenuItem>
                <div className="flex items-center gap-2.5 px-2 py-1.5">
                  <div className="flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
                    <UserIcon className="size-4" />
                  </div>
                  <div className="flex flex-col min-w-0 flex-1">
                    <span className="truncate text-xs font-medium text-foreground">
                      {user.name}
                    </span>
                    <span className="truncate text-[10px] uppercase font-semibold text-muted-foreground">
                      {user.role}
                    </span>
                  </div>
                </div>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton
                  onClick={() => setLogoutOpen(true)}
                  tooltip="Keluar"
                >
                  <LogOut />
                  <span>Keluar</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarFooter>
        </Sidebar>

        <div className="flex min-w-0 flex-1 flex-col">
          <SidebarInset>
            {/* Top Navbar */}
            <header className="sticky top-0 z-20 flex h-14 shrink-0 items-center justify-between gap-2 border-b bg-background px-4 md:rounded-t-xl">
              <div className="flex min-w-0 items-center gap-4">
                <SidebarTrigger />
                <Separator orientation="vertical" />
                {isSuperAdmin && workspaces.length > 0 ? (
                  <Select
                    value={workspaceId}
                    onValueChange={(value) => {
                      useAuthStore.getState().setActiveWorkspace(value ?? undefined);
                      void queryClient.invalidateQueries();
                    }}
                  >
                    <SelectTrigger className="w-40" aria-label="Workspace aktif">
                      <SelectValue placeholder="Pilih workspace" />
                    </SelectTrigger>
                    <SelectContent>
                      {workspaces.map((w) => (
                        <SelectItem key={w.id} value={w.id}>
                          {w.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                ) : null}
                {activeProject && (
                  <div className="flex items-center gap-2">
                    <span className="truncate text-sm font-medium text-foreground">
                      {activeProject.name}
                    </span>
                    {activeProject.section && (
                      <Badge
                        variant="outline"
                        className="hidden md:inline-flex"
                      >
                        {activeProject.section}
                      </Badge>
                    )}
                    {activeProject.plant && (
                      <Badge
                        variant="outline"
                        className="hidden md:inline-flex"
                      >
                        {activeProject.plant}
                      </Badge>
                    )}
                  </div>
                )}
              </div>

              <div className="flex items-center gap-3">
                <ModeToggle />
              </div>
            </header>

            {/* Main Page Area */}
            <main className="flex-1 p-6 min-w-0">
              <Outlet />
            </main>
          </SidebarInset>
        </div>
      </SidebarProvider>

      <AlertDialog open={isLogoutOpen} onOpenChange={setLogoutOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Keluar dari aplikasi?</AlertDialogTitle>
            <AlertDialogDescription>
              Sesi Anda akan berakhir. Silakan masuk kembali untuk melanjutkan.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel variant="ghost">Batal</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              onClick={() => {
                setLogoutOpen(false);
                void logout();
              }}
            >
              Keluar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </TooltipProvider>
  );
}
