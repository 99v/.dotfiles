#define _POSIX_C_SOURCE 199309L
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
#include <time.h>
#include <linux/input.h>
#include <linux/uinput.h>

typedef struct {
    int hz, snapback_ms, mid_debounce_ms, mid_max_ms;
    double alpha, dyn_alpha, base, slope, power, max_gain, knee;
    double deadzone, micro_step, y_ratio, up_boost, right_boost, scale, scroll_speed;
    double vec_smooth, spline_up, ortho_damp, phase_lead, release_brake, dt_weight, trend_lead;
} Config;

static double now_sec(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return ts.tv_sec + ts.tv_nsec * 1e-9;
}

static int find_tp(char *po, size_t psz, char *no, size_t nsz) {
    DIR *d = opendir("/dev/input");
    if (!d) return -1;
    struct dirent *e;
    while ((e = readdir(d))) {
        if (strncmp(e->d_name, "event", 5)) continue;
        char sp[512], nm[256] = {0}, lw[256];
        snprintf(sp, sizeof(sp), "/sys/class/input/%s/device/name", e->d_name);
        FILE *f = fopen(sp, "r");
        if (!f) continue;
        if (fgets(nm, sizeof(nm), f)) {
            nm[strcspn(nm, "\r\n")] = 0;
            for (size_t i = 0; i <= strlen(nm); i++) lw[i] = tolower((unsigned char)nm[i]);
            if (strstr(lw, "trackpoint")) {
                snprintf(po, psz, "/dev/input/%s", e->d_name);
                snprintf(no, nsz, "%s", nm);
                fclose(f); closedir(d); return 0;
            }
        }
        fclose(f);
    }
    closedir(d); return -1;
}

static void emit(int fd, uint16_t t, uint16_t c, int32_t v) {
    struct input_event ie = { .type = t, .code = c, .value = v };
    if (write(fd, &ie, sizeof(ie)) < 0) {}
}

int main(int argc, char **argv) {
    Config c = {
        .hz = 240, .snapback_ms = 35, .mid_debounce_ms = 40, .mid_max_ms = 260,
        .alpha = 0.30, .dyn_alpha = 0.25, .base = 3.48, .slope = 0.93, .power = 1.10, .max_gain = 15.6, .knee = 0.00,
        .deadzone = 0.00, .micro_step = 0.73, .y_ratio = 0.50, .up_boost = 1.00, .right_boost = 1.00, .scale = 0.10, .scroll_speed = 0.25,
        .vec_smooth = 0.73, .spline_up = 0.60, .ortho_damp = 0.49, .phase_lead = 0.25, .release_brake = 0.55, .dt_weight = 0.40, .trend_lead = 0.20
    };
    for (int i = 1; i + 1 < argc; i++) {
        if      (!strcmp(argv[i], "--engine"))          i++;
        else if (!strcmp(argv[i], "--hz"))              c.hz              = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--snapback-ms"))     c.snapback_ms     = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--mid-debounce-ms")) c.mid_debounce_ms = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--mid-max-ms"))      c.mid_max_ms      = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--alpha"))           c.alpha           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--dyn-alpha"))       c.dyn_alpha       = atof(argv[++i]);
        else if (!strcmp(argv[i], "--base"))            c.base            = atof(argv[++i]);
        else if (!strcmp(argv[i], "--slope"))           c.slope           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--power"))           c.power           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--max-gain"))        c.max_gain        = atof(argv[++i]);
        else if (!strcmp(argv[i], "--knee"))            c.knee            = atof(argv[++i]);
        else if (!strcmp(argv[i], "--deadzone"))        c.deadzone        = atof(argv[++i]);
        else if (!strcmp(argv[i], "--micro-step"))      c.micro_step      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--y-ratio"))         c.y_ratio         = atof(argv[++i]);
        else if (!strcmp(argv[i], "--up-boost"))        c.up_boost        = atof(argv[++i]);
        else if (!strcmp(argv[i], "--right-boost"))     c.right_boost     = atof(argv[++i]);
        else if (!strcmp(argv[i], "--scale"))           c.scale           = atof(argv[++i]);
        else if (!strcmp(argv[i], "--scroll-speed"))    c.scroll_speed    = atof(argv[++i]);
        else if (!strcmp(argv[i], "--vec-smooth"))      c.vec_smooth      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--spline-up"))       c.spline_up       = atof(argv[++i]);
        else if (!strcmp(argv[i], "--ortho-damp"))      c.ortho_damp      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--phase-lead"))      c.phase_lead      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--release-brake"))   c.release_brake   = atof(argv[++i]);
        else if (!strcmp(argv[i], "--dt-weight"))       c.dt_weight       = atof(argv[++i]);
        else if (!strcmp(argv[i], "--trend-lead"))      c.trend_lead      = atof(argv[++i]);
    }
    if (c.hz < 30) c.hz = 30; if (c.hz > 1000) c.hz = 1000;
    if (c.alpha <= 0.0) c.alpha = 0.01; if (c.alpha > 1.0) c.alpha = 1.0;

    char sp[512], dn[256];
    if (find_tp(sp, sizeof(sp), dn, sizeof(dn)) < 0) return 1;
    int sfd = open(sp, O_RDONLY | O_NONBLOCK);
    if (sfd < 0 || ioctl(sfd, EVIOCGRAB, 1) < 0) return 1;

    int ufd = open("/dev/uinput", O_WRONLY | O_NONBLOCK);
    if (ufd < 0) return 1;
    ioctl(ufd, UI_SET_EVBIT, EV_KEY); ioctl(ufd, UI_SET_EVBIT, EV_REL);
    ioctl(ufd, UI_SET_KEYBIT, BTN_LEFT); ioctl(ufd, UI_SET_KEYBIT, BTN_RIGHT); ioctl(ufd, UI_SET_KEYBIT, BTN_MIDDLE);
    ioctl(ufd, UI_SET_RELBIT, REL_X); ioctl(ufd, UI_SET_RELBIT, REL_Y);
    ioctl(ufd, UI_SET_RELBIT, REL_WHEEL); ioctl(ufd, UI_SET_RELBIT, REL_HWHEEL);
#ifdef REL_WHEEL_HI_RES
    ioctl(ufd, UI_SET_RELBIT, REL_WHEEL_HI_RES);
    ioctl(ufd, UI_SET_RELBIT, REL_HWHEEL_HI_RES);
#endif

    struct uinput_setup us = { .id = { BUS_USB, 0x17ef, 0x6009, 1 } };
    strcpy(us.name, "Elan TrackPoint Smooth");
    ioctl(ufd, UI_DEV_SETUP, &us); ioctl(ufd, UI_DEV_CREATE);
    nanosleep(&(struct timespec){0, 150000000}, NULL);
    printf("Active: %s (%s) | hz=%d\n", sp, dn, c.hz);
    fflush(stdout);

    struct pollfd pfd = { .fd = sfd, .events = POLLIN };
    double tx = 0, ty = 0, rx = 0, ry = 0, cur_alpha = c.alpha;
    double last_pkt = 0, last_tick = now_sec(), last_fast_t = 0, last_dir_x = 0, last_dir_y = 0, dir_x = 0, dir_y = 0, cross_x = 0, cross_y = 0, last_cx_t = 0, last_cy_t = 0;
    double sp_x0 = 0, sp_y0 = 0, sp_x1 = 0, sp_y1 = 0, sp_x2 = 0, sp_y2 = 0, sp_t = 0, lead_px = 0, lead_py = 0, lead_t = 0;
    double tr_bx = 0, tr_by = 0, tr_px = 0, tr_py = 0;
    int32_t ax = 0, ay = 0;
    int mid_down = 0, mid_scrolled = 0, scroll_axis = 0, mid_rel_pending = 0;
    double mid_down_t = 0.0, mid_rel_t = 0.0, last_scroll_t = 0.0;
    double scr_rx = 0, scr_ry = 0, scr_vx = 0, scr_vy = 0;
    int32_t det_x = 0, det_y = 0, scr_acc_x = 0, scr_acc_y = 0;
    int ms = 1000 / c.hz < 1 ? 1 : 1000 / c.hz;

    while (1) {
        int pr = poll(&pfd, 1, ms);
        if (pr > 0) {
            if (pfd.revents & (POLLHUP | POLLERR | POLLNVAL)) break;
            if (pfd.revents & POLLIN) {
            struct input_event ie;
            while (read(sfd, &ie, sizeof(ie)) == sizeof(ie)) {
                if (ie.type == EV_REL) {
                    if (ie.code == REL_X) ax += ie.value;
                    else if (ie.code == REL_Y) ay += ie.value;
                    else { emit(ufd, EV_REL, ie.code, ie.value); emit(ufd, EV_SYN, SYN_REPORT, 0); }
                } else if (ie.type == EV_KEY) {
                    if (ie.code == BTN_MIDDLE && c.scroll_speed > 0.0) {
                        if (ie.value == 1) {
                            if (mid_rel_pending) {
                                mid_rel_pending = 0;
                            } else {
                                mid_down = 1; mid_scrolled = 0; scroll_axis = 0;
                                mid_down_t = now_sec();
                                scr_acc_x = scr_acc_y = det_x = det_y = 0;
                            }
                        } else if (ie.value == 0 && mid_down) {
                            mid_rel_pending = 1;
                            mid_rel_t = now_sec();
                        }
                    } else {
                        emit(ufd, EV_KEY, ie.code, ie.value); emit(ufd, EV_SYN, SYN_REPORT, 0);
                    }
                } else if (ie.type == EV_SYN && (ax || ay)) {
                    if (mid_down && c.scroll_speed > 0.0) {
                        scr_acc_x += ax; scr_acc_y += ay;
                        if (scroll_axis == 0) {
                            if (abs(scr_acc_y) >= 4 && abs(scr_acc_y) >= abs(scr_acc_x)) scroll_axis = 1;
                            else if (abs(scr_acc_x) >= 4) scroll_axis = 2;
                        }
                        if (scroll_axis == 1) { scr_vy += (-ay) * 18.0 * c.scroll_speed; mid_scrolled = 1; last_scroll_t = now_sec(); }
                        else if (scroll_axis == 2) { scr_vx += ax * 18.0 * c.scroll_speed; mid_scrolled = 1; last_scroll_t = now_sec(); }
                        ax = ay = 0;
                        continue;
                    }
                    double now_ev = now_sec();
                    double dx = ax * (ax > 0 ? c.right_boost : 1.0);
                    double dy = ay * c.y_ratio * (ay < 0 ? c.up_boost : 1.0);
                    double mag = hypot(dx, dy);

                    if (mag > 0.0 && mag <= 1.5 && c.snapback_ms > 0 && (now_ev - last_fast_t) < (c.snapback_ms / 1000.0) && (dx * last_dir_x + dy * last_dir_y) < 0.0) {
                        ax = ay = 0;
                        continue;
                    }
                    if (mag >= 3.0) {
                        last_fast_t = now_ev;
                        last_dir_x = dx;
                        last_dir_y = dy;
                    }
                    if (dx * tx < 0.0) tx = 0.0;
                    if (dy * ty < 0.0) ty = 0.0;

                    if (mag > 0.0) {
                        if (fabs(dx) > 0.0) { cross_x = dx; last_cx_t = now_ev; }
                        if (fabs(dy) > 0.0) { cross_y = dy; last_cy_t = now_ev; }

                        double vdx = dx, vdy = dy;
                        if (c.vec_smooth > 0.0 && mag <= 3.0) {
                            double dt_cx = now_ev - last_cx_t, dt_cy = now_ev - last_cy_t;
                            if (vdx == 0.0 && dt_cx > 0.0 && dt_cx < 0.055 && (cross_x * dir_x) > 0.0)
                                vdx = cross_x * (1.0 - dt_cx / 0.055) * 0.65 * c.vec_smooth;
                            if (vdy == 0.0 && dt_cy > 0.0 && dt_cy < 0.055 && (cross_y * dir_y) > 0.0)
                                vdy = cross_y * (1.0 - dt_cy / 0.055) * 0.65 * c.vec_smooth;
                        }
                        double vmag = hypot(vdx, vdy);
                        double ux = vdx / vmag, uy = vdy / vmag;

                        if ((now_ev - last_pkt) > 0.045 || (ux * dir_x + uy * dir_y) < 0.0 || c.vec_smooth <= 0.0) {
                            dir_x = ux; dir_y = uy;
                        } else {
                            double sin_theta = fabs(ux * dir_y - uy * dir_x);
                            double curve_fade = 1.0 - sin_theta * 1.35;
                            if (curve_fade < 0.10) curve_fade = 0.10;
                            double speed_fade = (mag >= 4.0) ? 0.15 : (1.0 - 0.2 * (mag - 1.0));
                            double w = c.vec_smooth * speed_fade * curve_fade;
                            if (w > 0.94) w = 0.94;
                            dir_x = dir_x * w + ux * (1.0 - w);
                            dir_y = dir_y * w + uy * (1.0 - w);
                            double dlen = hypot(dir_x, dir_y);
                            if (dlen > 1e-6) { dir_x /= dlen; dir_y /= dlen; }
                        }
                        if (c.ortho_damp > 0.0 && mag <= 4.5 && hypot(dir_x, dir_y) > 0.5) {
                            double along = dx * dir_x + dy * dir_y;
                            double perp_x = dx - along * dir_x;
                            double perp_y = dy - along * dir_y;
                            double damp = 1.0 - (c.ortho_damp * 0.65);
                            dx = along * dir_x + perp_x * damp;
                            dy = along * dir_y + perp_y * damp;
                            mag = hypot(dx, dy);
                            if (mag > 1e-6) { dir_x = dx / mag; dir_y = dy / mag; }
                        } else {
                            dx = dir_x * mag;
                            dy = dir_y * mag;
                        }
                    }

                    if (c.phase_lead > 0.0 && mag > 0.0) {
                        if ((now_ev - lead_t) < 0.045 && (dx * lead_px + dy * lead_py) > 0.0) {
                            double dvx = dx - lead_px, dvy = dy - lead_py;
                            double dvmag = hypot(dvx, dvy);
                            if (dvmag > mag * 0.6) {
                                dvx *= (mag * 0.6) / dvmag;
                                dvy *= (mag * 0.6) / dvmag;
                            }
                            dx += dvx * c.phase_lead * 0.55;
                            dy += dvy * c.phase_lead * 0.55;
                            mag = hypot(dx, dy);
                        }
                        lead_px = dx; lead_py = dy; lead_t = now_ev;
                    }

                    double raw_dt = (last_pkt > 0.0) ? (now_ev - last_pkt) : 0.012;
                    last_pkt = now_ev;

                    if (mag > c.deadzone) {
                        double dyn_t = (mag - 1.4) / 4.5;
                        if (dyn_t < 0.0) dyn_t = 0.0;
                        if (dyn_t > 1.0) dyn_t = 1.0;
                        double target_alpha = c.alpha + (0.86 - c.alpha) * c.dyn_alpha * dyn_t;
                        if (target_alpha > cur_alpha) cur_alpha = target_alpha;
                        else cur_alpha += (target_alpha - cur_alpha) * 0.35;

                        if (c.dt_weight > 0.0 && mag <= 2.0 && raw_dt > 0.012 && raw_dt < 0.080) {
                            double w_dt = pow(0.012 / raw_dt, c.dt_weight * 0.85);
                            if (w_dt < 0.25) w_dt = 0.25;
                            dx *= w_dt; dy *= w_dt; mag *= w_dt;
                        }

                        if (c.spline_up > 0.0) {
                            if ((now_ev - sp_t) > 0.05 || (dx * sp_x2 + dy * sp_y2) < 0.0) {
                                sp_x0 = sp_x1 = sp_x2 = dx;
                                sp_y0 = sp_y1 = sp_y2 = dy;
                            } else {
                                sp_x0 = sp_x1; sp_y0 = sp_y1;
                                sp_x1 = sp_x2; sp_y1 = sp_y2;
                                sp_x2 = dx;    sp_y2 = dy;
                                dx += 0.25 * (sp_x2 - sp_x0) * c.spline_up;
                                dy += 0.25 * (sp_y2 - sp_y0) * c.spline_up;
                                mag = hypot(dx, dy);
                            }
                            sp_t = now_ev;
                        }

                        double eff_mag = (mag > c.knee) ? (mag - c.knee) : 0.0;
                        double g = c.base + (eff_mag > 0.0 ? c.slope * pow(eff_mag / 1.5, c.power) : 0.0);
                        if (g > c.max_gain) g = c.max_gain;
                        double ix = dx * g, iy = dy * g;

                        if (c.trend_lead > 0.0) {
                            if (raw_dt > 0.045 || (ix * tr_px + iy * tr_py) < 0.0) {
                                tr_bx = tr_by = 0.0;
                            } else {
                                double decay = exp(-raw_dt * 45.0);
                                tr_bx = 0.40 * (ix - tr_px) + 0.60 * tr_bx * decay;
                                tr_by = 0.40 * (iy - tr_py) + 0.60 * tr_by * decay;
                            }
                            tr_px = ix; tr_py = iy;
                            double lead_x = tr_bx * c.trend_lead * 0.65;
                            double lead_y = tr_by * c.trend_lead * 0.65;
                            double lim = hypot(ix, iy) * 0.45;
                            double lmag = hypot(lead_x, lead_y);
                            if (lmag > lim && lmag > 1e-6) {
                                lead_x *= lim / lmag;
                                lead_y *= lim / lmag;
                            }
                            ix += lead_x;
                            iy += lead_y;
                        }

                        if (c.micro_step > 0.0 && raw_dt > 0.110 && abs(ax) <= 1 && abs(ay) <= 1 && c.scale > 0.0) {
                            double im = hypot(ix, iy), target_m = 1.02 / c.scale;
                            if (im > target_m) {
double s_ms = 1.0 - c.micro_step * (1.0 - target_m / im);
ix *= s_ms; iy *= s_ms; rx = 0.0; ry = 0.0;
}
}
tx += ix; ty += iy;
}
ax = ay = 0;
}
}
}
        }
if (fabs(scr_vx) > 0.2 || fabs(scr_vy) > 0.2) {
double sx = scr_vx * 0.35, sy = scr_vy * 0.35;
scr_vx -= sx; scr_vy -= sy;
scr_rx += sx; scr_ry += sy;
int32_t hx = (int32_t)trunc(scr_rx), hy = (int32_t)trunc(scr_ry);
scr_rx -= hx; scr_ry -= hy;
if (hx || hy) {
#ifdef REL_WHEEL_HI_RES
if (hy) emit(ufd, EV_REL, REL_WHEEL_HI_RES, hy);
if (hx) emit(ufd, EV_REL, REL_HWHEEL_HI_RES, hx);
#endif
det_y += hy; det_x += hx;
int32_t wy = det_y / 120, wx = det_x / 120;
if (wy) { emit(ufd, EV_REL, REL_WHEEL, wy); det_y -= wy * 120; }
if (wx) { emit(ufd, EV_REL, REL_HWHEEL, wx); det_x -= wx * 120; }
emit(ufd, EV_SYN, SYN_REPORT, 0);
}
} else { scr_vx = scr_vy = 0; }
int32_t ox = 0, oy = 0;
double now = now_sec();
if (mid_rel_pending && (now - mid_rel_t) * 1000.0 >= c.mid_debounce_ms) {
double held_ms = (mid_rel_t - mid_down_t) * 1000.0;
int after_scroll = (last_scroll_t > 0.0 && (mid_rel_t - last_scroll_t) < 0.22);
if (!mid_scrolled && !after_scroll && held_ms >= 15.0 && (c.mid_max_ms <= 0 || held_ms <= c.mid_max_ms)) {
emit(ufd, EV_KEY, BTN_MIDDLE, 1); emit(ufd, EV_SYN, SYN_REPORT, 0);
emit(ufd, EV_KEY, BTN_MIDDLE, 0); emit(ufd, EV_SYN, SYN_REPORT, 0);
}
mid_down = 0; scroll_axis = 0; mid_rel_pending = 0;
}
double tick_dt = now - last_tick;
if (tick_dt <= 0.0 || tick_dt > 0.02) tick_dt = 1.0 / c.hz;
last_tick = now;
if (fabs(tx) < 0.01 && fabs(ty) < 0.01) {
tx = ty = 0;
cur_alpha = c.alpha;
continue;
}
double eff_alpha = cur_alpha;
if (c.release_brake > 0.0 && last_pkt > 0.0) {
double idle_t = now - last_pkt;
if (idle_t > 0.014) {
double ramp = (idle_t - 0.014) / 0.025;
if (ramp > 1.0) ramp = 1.0;
double target_a = eff_alpha + (0.92 - eff_alpha) * c.release_brake;
eff_alpha = eff_alpha + (target_a - eff_alpha) * ramp;
}
}
double step_alpha = (eff_alpha >= 0.999) ? 1.0 : (1.0 - pow(1.0 - eff_alpha, tick_dt * 250.0));
double sx = tx * step_alpha, sy = ty * step_alpha;
tx -= sx; ty -= sy; rx += sx * c.scale; ry += sy * c.scale;
ox = (int32_t)trunc(rx); oy = (int32_t)trunc(ry);
rx -= ox; ry -= oy;
if (ox || oy) {
if (ox) emit(ufd, EV_REL, REL_X, ox);
if (oy) emit(ufd, EV_REL, REL_Y, oy);
emit(ufd, EV_SYN, SYN_REPORT, 0);
}
}
    ioctl(ufd, UI_DEV_DESTROY);
    close(ufd);
    close(sfd);
    return 1;
}
