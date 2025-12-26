- [ ] Include makemkv settings file
- [ ] run rip.sh on a regular cron job
- [ ] mount cd drive in docker so everything is self-contained
- [ ] log errors somewhere
- [ ] really consider converting to a real programming language


## Go rewrite

- [ ] switch FS implementation for OS

I think we want to strictly couple to the physical filesystem in this case. 
- dealing with symlinks is a PITA. Since none-OS abtractions of FS woudln't have them, we're constantly switching between FS and OS packages.
