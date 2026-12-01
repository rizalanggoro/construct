import { ProjectForm } from "@/components/projects";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/projects/$id/edit/")({
  component: ProjectEditPage,
});

function ProjectEditPage() {
  const { id } = Route.useParams();
  return <ProjectForm id={id} />;
}
