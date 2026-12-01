# A skill synced from a repository outside Terraform.
data "archestra_skill" "demo_video_recorder" {
  name = "demo-video-recorder"
}

resource "archestra_agent" "fixer" {
  name = "Fixer"

  skills = {
    mode = "manual"
    allowed = [{
      source   = "native"
      skill_id = data.archestra_skill.demo_video_recorder.id
    }]
    excluded = []
  }
}
