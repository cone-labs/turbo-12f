import { SettingsGroup, SettingsRow, SettingsRows } from "@/components/account/settings-group"
import { useMotionPause } from "@/components/cone-labs/motion-pause"
import { Switch } from "@/components/cone-labs/switch"

/** The page-wide pause for animations that run without end (WCAG 2.2.2), also in the account menu. Kept per browser. */
export function MotionSettings() {
  const [paused, setPaused] = useMotionPause()
  return (
    <SettingsGroup id="motion" title="Motion">
      <SettingsRows label="Motion">
        <SettingsRow
          title={<label htmlFor="pause-animations">Pause animations</label>}
          detail="Stops the racing kerb and other animations that run without end. Saved in this browser."
          action={<Switch id="pause-animations" checked={paused} onCheckedChange={(checked) => setPaused(Boolean(checked))} />}
        />
      </SettingsRows>
    </SettingsGroup>
  )
}
