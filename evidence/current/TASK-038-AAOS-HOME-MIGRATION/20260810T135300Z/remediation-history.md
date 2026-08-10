# Remediation history

The first reboot showed a valid AegisDrive HOME role but temporarily retained
`com.android.car.settings/.FallbackHome` as the resumed activity during the headless system
user to foreground-user transition. The cause was that the side-loaded HOME activity was
not direct-boot aware.

One bounded manifest remediation added `android:directBootAware="true"`. The final formal
replay then reached `sys.boot_completed=1`, foreground user 10, resolved HOME to
`com.aegisdrive.cockpit/.MainActivity`, and resumed the same activity without launching it
from the application list.
