# what does lsblk actually do?

as the name implies, it list out block devices

- it does this by looking at udev db or sysfs

sysfs is a virtual filesystem providing access to block devices and attributes (among other things)
- It is stored in RAM
- is located at `/sys/`

```
/sys/
├── block/          # Block devices (hard drives, SSDs, etc.)
├── bus/            # System buses (PCI, USB, I2C, etc.)
├── class/          # Device classes (network, graphics, etc.)
├── dev/            # Device nodes organized by major:minor numbers
├── devices/        # Device hierarchy as seen by kernel
├── firmware/       # Firmware-specific information
├── fs/             # Filesystem-specific information
├── hypervisor/     # Hypervisor-specific information (if running in VM)
├── kernel/         # Kernel-specific information and tunables
├── module/         # Loaded kernel modules
└── power/          # System power management
```

in this case we care about `/sys/block/`

Optical drive is the right term here. Stop calling them cd drives

In theory, all the attributes exposed by the driver api from the kernel should be available via sysfs

https://www.kernel.org/doc/html/latest/cdrom/cdrom-standard.html

Let's try finding the speed attribute

# Go bits 

Use packages
- file/path
- os 
