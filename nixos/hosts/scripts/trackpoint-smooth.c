#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <fcntl.h>
#include <dirent.h>
#include <math.h>
#include <poll.h>
#include <ctype.h>
#include <linux/input.h>
#include <linux/uinput.h>

typedef struct {
    int hz;
    double alpha;
    double base;
    double slope;
    double power;
    double max_gain;
    double deadzone;
    double y_ratio;
} Config;

static int find_trackpoint(char *path_out, size_t path_sz, char *name_out, size_t name_sz) {
    DIR *d = opendir("/dev/input");
    if (!d) return -1;
    struct dirent *ent;
    while ((ent = readdir(d))) {
        if (strncmp(ent->d_name, "event", 5) != 0) continue;
        char sys_path[256], name[256] = {0};
        snprintf(sys_path, sizeof(sys_path), "/sys/class/input/%s/device/name", ent->d_name);
        FILE *f = fopen(sys_path, "r");
        if (!f) continue;
        if (fgets(name, sizeof(name), f)) {
            name[strcspn(name, "\r\n")] = 0;
            char low[256];
            for (size_t i = 0; i <= strlen(name); i++) low[i] = tolower((unsigned char)name[i]);
            if (strstr(low, "trackpoint")) {
                snprintf(path_out, path_sz, "/dev/input/%s", ent->d_name);
                snprintf(name_out, name_sz, "%s", name);
                fclose(f);
                closedir(d);
                return 0;
            }
        }
        fclose(f);
    }
    closedir(d);
    return -1;
}

static void emit(int fd, uint16_t type, uint16_t code, int32_t val) {
    struct input_event ie = {0};
    ie.type = type;
    ie.code = code;
    ie.value = val;
    write(fd, &ie, sizeof(ie));
}

static void parse_args(int argc, char **argv, Config *cfg) {
    for (int i = 1; i < argc; i++) {
        if (strcmp(argv[i], "-h") == 0 || strcmp(argv[i], "--help") == 0) {
            printf("Usage: %s [--hz N] [--alpha F] [--base F] [--slope F] [--power F] [--max-gain F] [--deadzone F] [--y-ratio F]\n", argv[0]);
            exit(0);
        }
        if (i + 1 >= argc) continue;
        if      (strcmp(argv[i], "--hz") == 0)       cfg->hz       = atoi(argv[++i]);
        else if (strcmp(argv[i], "--alpha") == 0)    cfg->alpha    = atof(argv[++i]);
        else if (strcmp(argv[i], "--base") == 0)     cfg->base     = atof(argv[++i]);
        else if (strcmp(argv[i], "--slope") == 0)    cfg->slope    = atof(argv[++i]);
        else if (strcmp(argv[i], "--power") == 0)    cfg->power    = atof(argv[++i]);
        else if (strcmp(argv[i], "--max-gain") == 0) cfg->max_gain = atof(argv[++i]);
        else if (strcmp(argv[i], "--deadzone") == 0) cfg->deadzone = atof(argv[++i]);
        else if (strcmp(argv[i], "--y-ratio") == 0)  cfg->y_ratio  = atof(argv[++i]);
    }
    if (cfg->hz < 30) cfg->hz = 30;
    if (cfg->hz > 1000) cfg->hz = 1000;
    if (cfg->alpha <= 0.0) cfg->alpha = 0.01;
    if (cfg->alpha > 1.0) cfg->alpha = 1.0;
}

int main(int argc, char **argv) {
    Config cfg = {
        .hz       = 250,
        .alpha    = 0.22,
        .base     = 0.65,
        .slope    = 0.55,
        .power    = 1.0,
        .max_gain = 12.0,
        .deadzone = 0.0,
        .y_ratio  = 1.0,
    };
    parse_args(argc, argv, &cfg);

    char src_path[128], dev_name[256];
    if (find_trackpoint(src_path, sizeof(src_path), dev_name, sizeof(dev_name)) < 0) {
        fprintf(stderr, "TrackPoint not found\n");
        return 1;
    }
    int sfd = open(src_path, O_RDONLY | O_NONBLOCK);
    if (sfd < 0) { perror("open src"); return 1; }
    if (ioctl(sfd, EVIOCGRAB, 1) < 0) { perror("EVIOCGRAB"); return 1; }

    int ufd = open("/dev/uinput", O_WRONLY | O_NONBLOCK);
    if (ufd < 0) { perror("open uinput"); return 1; }

    ioctl(ufd, UI_SET_EVBIT, EV_KEY);
    ioctl(ufd, UI_SET_EVBIT, EV_REL);
    ioctl(ufd, UI_SET_KEYBIT, BTN_LEFT);
    ioctl(ufd, UI_SET_KEYBIT, BTN_RIGHT);
    ioctl(ufd, UI_SET_KEYBIT, BTN_MIDDLE);
    ioctl(ufd, UI_SET_RELBIT, REL_X);
    ioctl(ufd, UI_SET_RELBIT, REL_Y);
    ioctl(ufd, UI_SET_RELBIT, REL_WHEEL);
    ioctl(ufd, UI_SET_RELBIT, REL_HWHEEL);

    struct uinput_setup usetup = {0};
    usetup.id.bustype = BUS_USB;
    usetup.id.vendor  = 0x17ef;
    usetup.id.product = 0x6009;
    strcpy(usetup.name, "Elan TrackPoint Smooth");
    ioctl(ufd, UI_DEV_SETUP, &usetup);
    ioctl(ufd, UI_DEV_CREATE);
    usleep(150000);

    printf("Active: %s (%s) | hz=%d alpha=%.2f base=%.2f slope=%.2f power=%.2f max_gain=%.1f deadzone=%.2f y_ratio=%.2f\n",
           src_path, dev_name, cfg.hz, cfg.alpha, cfg.base, cfg.slope, cfg.power, cfg.max_gain, cfg.deadzone, cfg.y_ratio);
    fflush(stdout);

    struct pollfd pfd = { .fd = sfd, .events = POLLIN };
    double target_x = 0, target_y = 0, rem_x = 0, rem_y = 0;
    int32_t acc_x = 0, acc_y = 0;
    int poll_ms = 1000 / cfg.hz;
    if (poll_ms < 1) poll_ms = 1;

    while (1) {
        int ret = poll(&pfd, 1, poll_ms);
        if (ret > 0 && (pfd.revents & POLLIN)) {
            struct input_event ie;
            while (read(sfd, &ie, sizeof(ie)) == sizeof(ie)) {
                if (ie.type == EV_REL) {
                    if (ie.code == REL_X) acc_x += ie.value;
                    else if (ie.code == REL_Y) acc_y += ie.value;
                    else { emit(ufd, EV_REL, ie.code, ie.value); emit(ufd, EV_SYN, SYN_REPORT, 0); }
                } else if (ie.type == EV_KEY) {
                    emit(ufd, EV_KEY, ie.code, ie.value);
                    emit(ufd, EV_SYN, SYN_REPORT, 0);
                } else if (ie.type == EV_SYN) {
                    if (acc_x || acc_y) {
                        double dx = (double)acc_x;
                        double dy = (double)acc_y * cfg.y_ratio;
                        double mag = hypot(dx, dy);
                        if (mag > cfg.deadzone) {
                            double gain = cfg.base + cfg.slope * pow(mag, cfg.power);
                            if (gain > cfg.max_gain) gain = cfg.max_gain;
                            target_x += dx * gain;
                            target_y += dy * gain;
                        }
                        acc_x = acc_y = 0;
                    }
                }
            }
        }

        if (fabs(target_x) < 0.01 && fabs(target_y) < 0.01) {
            target_x = target_y = 0;
            continue;
        }

        double sx = target_x * cfg.alpha;
        double sy = target_y * cfg.alpha;
        target_x -= sx;
        target_y -= sy;
        rem_x += sx;
        rem_y += sy;

        int32_t ox = (int32_t)trunc(rem_x);
        int32_t oy = (int32_t)trunc(rem_y);
        rem_x -= ox;
        rem_y -= oy;

        if (ox || oy) {
            if (ox) emit(ufd, EV_REL, REL_X, ox);
            if (oy) emit(ufd, EV_REL, REL_Y, oy);
            emit(ufd, EV_SYN, SYN_REPORT, 0);
        }
    }
    return 0;
}
