import { ProjectForm } from "@/components/projects";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/projects/new/")({
  component: ProjectNewPage,
});

function ProjectNewPage() {
  return <ProjectForm />;
}
