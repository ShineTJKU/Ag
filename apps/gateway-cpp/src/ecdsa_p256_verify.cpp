#include "aegisdrive_gateway/ecdsa_p256_verify.hpp"

#include <cstdint>
#include <cstring>

// ecdsa_p256_verify.cpp - dependency-free, cross-platform (MSVC + g++)
// strict ECDSA-P256 verification.
//
// A 256-bit integer is 4 x uint64 limbs, LITTLE-endian limb order (limb 0 least
// significant). No 128-bit integer type is used (MSVC does not fully support
// unsigned __int128): a 64x64 -> 128-bit product is produced with the portable
// schoolbook mul64x64, and all carries propagate with overflow detection.
//
// Modular multiplication uses plain products plus a clean binary long-division
// reducer (512 bit shifts, each a 4-limb compare + conditional subtract), so the
// correctness of every primitive is easy to audit and to cross-check against an
// independent Python reference. Inversion uses Fermat exponentiation (p and n
// prime). Point arithmetic is affine on the P-256 curve.
//
// VERIFY-only (no keygen / no sign): u1*G + u2*Q and the on-curve public-key
// check is the whole curve workload.

namespace aegisdrive {
namespace offline {

namespace {

using Limb = std::uint64_t;
static constexpr int WN = 4;  // 256 / 64

// P-256 prime p
static const unsigned char kP256[32] = {
    0xFF,0xFF,0xFF,0xFF,0x00,0x00,0x00,0x01,
    0x00,0x00,0x00,0x00,0x00,0x00,0x00,0x00,
    0x00,0x00,0x00,0x00,0xFF,0xFF,0xFF,0xFF,
    0xFF,0xFF,0xFF,0xFF,0xFF,0xFF,0xFF,0xFF
};
// curve order n
static const unsigned char kN256[32] = {
    0xFF,0xFF,0xFF,0xFF,0x00,0x00,0x00,0x00,
    0xFF,0xFF,0xFF,0xFF,0xFF,0xFF,0xFF,0xFF,
    0xBC,0xE6,0xFA,0xAD,0xA7,0x17,0x9E,0x84,
    0xF3,0xB9,0xCA,0xC2,0xFC,0x63,0x25,0x51
};
// generator Gx
static const unsigned char kGx[32] = {
    0x6B,0x17,0xD1,0xF2,0xE1,0x2C,0x42,0x47,
    0xF8,0xBC,0xE6,0xE5,0x63,0xA4,0x40,0xF2,
    0x77,0x03,0x7D,0x81,0x2D,0xEB,0x33,0xA0,
    0xF4,0xA1,0x39,0x45,0xD8,0x98,0xC2,0x96
};
// generator Gy
static const unsigned char kGy[32] = {
    0x4F,0xE3,0x42,0xE2,0xFE,0x1A,0x7F,0x9B,
    0x8E,0xE7,0xEB,0x4A,0x7C,0x0F,0x9E,0x16,
    0x2B,0xCE,0x33,0x57,0x6B,0x31,0x5E,0xCE,
    0xCB,0xB6,0x40,0x68,0x37,0xBF,0x51,0xF5
};
// curve coefficient b
static const unsigned char kB256[32] = {
    0x5A,0xC6,0x35,0xD8,0xAA,0x3A,0x93,0xE7,
    0xB3,0xEB,0xBD,0x55,0x76,0x98,0x86,0xBC,
    0x65,0x1D,0x06,0xB0,0xCC,0x53,0xB0,0xF6,
    0x3B,0xCE,0x3C,0x3E,0x27,0xD2,0x60,0x4B
};

// ---- conversion ----

void be_to_limbs(Limb out[WN], const unsigned char be[32]) {
    for (int i = 0; i < WN; ++i) {
        const int o = (WN - 1 - i) * 8;
        out[i] = 0;
        for (int b = 0; b < 8; ++b) out[i] = (out[i] << 8) | be[o + b];
    }
}

void limbs_to_be(unsigned char out[32], const Limb in[WN]) {
    for (int i = 0; i < WN; ++i) {
        const int o = (WN - 1 - i) * 8;
        for (int b = 0; b < 8; ++b) out[o + b] = (unsigned char)(in[i] >> (56 - 8 * b));
    }
}

// ---- primitive 64-bit ops (no 128-bit type) ----

unsigned addc64(Limb& S, Limb a, Limb b, unsigned cin) {
    Limb t = a + b;
    unsigned c = (t < a) ? 1 : 0;
    Limb t2 = t + cin;
    if (t2 < t) c += 1;
    S = t2;
    return c;
}

unsigned subc64(Limb& D, Limb a, Limb b, unsigned cin) {
    Limb t = a - b;
    unsigned br = (a < b) ? 1 : 0;
    Limb t2 = t - cin;
    if (cin && t == 0) br += 1;
    D = t2;
    return br;
}

void mul64x64(Limb a, Limb b, Limb& lo, Limb& hi) {
    Limb a0 = a & 0xFFFFFFFFULL, a1 = a >> 32;
    Limb b0 = b & 0xFFFFFFFFULL, b1 = b >> 32;
    Limb t = a0 * b0;
    Limb w0 = t & 0xFFFFFFFFULL;
    Limb k = t >> 32;
    t = a1 * b0 + k;
    Limb w1 = t & 0xFFFFFFFFULL;
    Limb w2 = t >> 32;
    t = a0 * b1 + w1;
    Limb k2 = t >> 32;
    lo = (t << 32) | w0;
    hi = a1 * b1 + w2 + k2;
}

// ---- 256-bit helpers ----

bool is_zero(const Limb a[WN]) { return (a[0] | a[1] | a[2] | a[3]) == 0; }

bool a_lt_b(const Limb a[WN], const Limb b[WN]) {
    for (int i = WN - 1; i >= 0; --i) if (a[i] != b[i]) return a[i] < b[i];
    return false;
}

bool a_eq_b(const Limb a[WN], const Limb b[WN]) {
    return (a[0]==b[0]) && (a[1]==b[1]) && (a[2]==b[2]) && (a[3]==b[3]);
}

unsigned carry_add(Limb r[WN], const Limb a[WN], const Limb b[WN]) {
    unsigned c = 0;
    for (int i = 0; i < WN; ++i) c = addc64(r[i], a[i], b[i], c);
    return c;
}

unsigned borrow_sub(Limb r[WN], const Limb a[WN], const Limb b[WN]) {
    unsigned br = 0;
    for (int i = 0; i < WN; ++i) br = subc64(r[i], a[i], b[i], br);
    return br;
}

// add 128-bit (hi,lo) at position pos in array x (len limbs).
void add_128_at(Limb* x, int len, int pos, Limb hi, Limb lo) {
    unsigned c = addc64(x[pos], x[pos], lo, 0);
    int i = pos + 1;
    while ((c || hi) && i < len) {
        Limb h = hi;
        hi = 0;
        c = addc64(x[i], x[i], h, c);
        ++i;
    }
}

void bignum_mul8(Limb out[8], const Limb a[WN], const Limb b[WN]) {
    for (int i = 0; i < 8; ++i) out[i] = 0;
    for (int i = 0; i < WN; ++i) {
        if (a[i] == 0) continue;
        for (int j = 0; j < WN; ++j) {
            if (b[j] == 0) continue;
            Limb lo, hi;
            mul64x64(a[i], b[j], lo, hi);
            add_128_at(out, 8, i + j, hi, lo);
        }
    }
}

// Binary long division with a 5-limb accumulator. acc < m invariant is kept:
// after shift+append acc < 2m, so subtract m at most once to restore acc < m.
void reduce_512_to_256(Limb r[WN], const Limb x[8], const Limb m[WN]) {
    Limb acc[5] = {0,0,0,0,0};
    for (int bit = 511; bit >= 0; --bit) {
        // shift acc left by 1 (5 limbs): bit 63 of limb i-1 moves into bit 0 of
        // limb i, so iterate ascending.
        {
            Limb carry = 0;
            for (int i = 0; i < 5; ++i) {
                Limb nh = acc[i] >> 63;
                acc[i] = (acc[i] << 1) | carry;
                carry = nh;
            }
        }
        // append next bit of x into bit 0
        int limb = bit / 64;
        int w = bit % 64;
        acc[0] |= (x[limb] >> w) & 1;
        // cmp: acc >= m ?
        bool ge = false;
        if (acc[4] != 0) {
            ge = true;  // acc >= 2^256 > m
        } else {
            ge = !a_lt_b(acc, m);
        }
        if (ge) {
            // acc -= m across 5 limbs
            unsigned br = 0;
            for (int i = 0; i < 5; ++i) br = subc64(acc[i], acc[i], (i<4)?m[i]:0, br);
        }
    }
    for (int i = 0; i < WN; ++i) r[i] = acc[i];
}

void mul_mod(Limb r[WN], const Limb a[WN], const Limb b[WN], const Limb m[WN]) {
    Limb prod[8];
    bignum_mul8(prod, a, b);
    reduce_512_to_256(r, prod, m);
}

void add_mod(Limb r[WN], const Limb a[WN], const Limb b[WN], const Limb m[WN]) {
    Limb t[WN];
    unsigned carry = carry_add(t, a, b);
    if (carry || !a_lt_b(t, m)) {
        unsigned br = 0;
        for (int i = 0; i < WN; ++i) br = subc64(t[i], t[i], m[i], br);
    }
    for (int i = 0; i < WN; ++i) r[i] = t[i];
}

void sub_mod(Limb r[WN], const Limb a[WN], const Limb b[WN], const Limb m[WN]) {
    Limb t[WN];
    unsigned br = borrow_sub(t, a, b);
    if (br) {
        unsigned c = 0;
        for (int i = 0; i < WN; ++i) c = addc64(t[i], t[i], m[i], c);
    }
    for (int i = 0; i < WN; ++i) r[i] = t[i];
}

void pow_mod(Limb r[WN], const Limb base[WN], const Limb exp[WN], const Limb m[WN]) {
    Limb result[WN] = {1,0,0,0};
    Limb b[WN];
    for (int i = 0; i < WN; ++i) b[i] = base[i];
    if (!a_lt_b(b, m)) {
        Limb t[8];
        for (int i = 0; i < WN; ++i) t[i] = b[i];
        for (int i = WN; i < 8; ++i) t[i] = 0;
        reduce_512_to_256(b, t, m);
    }
    for (int bit = 255; bit >= 0; --bit) {
        mul_mod(result, result, result, m);
        int limb = bit / 64;
        int w = bit % 64;
        if ((exp[limb] >> w) & 1) mul_mod(result, result, b, m);
    }
    for (int i = 0; i < WN; ++i) r[i] = result[i];
}

void inv_mod(Limb r[WN], const Limb a[WN], const Limb m[WN]) {
    Limb e[WN];
    Limb two[WN] = {2,0,0,0};
    sub_mod(e, m, two, m);
    pow_mod(r, a, e, m);
}

// ---- P-256 affine point arithmetic ----

struct Point {
    Limb x[WN];
    Limb y[WN];
    bool infinity;
};

void point_infinity(Point* P) {
    P->infinity = true;
    for (int i = 0; i < WN; ++i) { P->x[i] = 0; P->y[i] = 0; }
}

void point_double(Point* R, const Point* P, const Limb p[WN], const Limb a[WN]) {
    if (P->infinity || is_zero(P->y)) { point_infinity(R); return; }
    Limb x2[WN]; mul_mod(x2, P->x, P->x, p);
    Limb three_x2[WN]; add_mod(three_x2, x2, x2, p); add_mod(three_x2, three_x2, x2, p);
    Limb num[WN]; add_mod(num, three_x2, a, p);
    Limb den[WN]; add_mod(den, P->y, P->y, p);
    Limb dinv[WN]; inv_mod(dinv, den, p);
    Limb lambda[WN]; mul_mod(lambda, num, dinv, p);
    Limb lam2[WN]; mul_mod(lam2, lambda, lambda, p);
    Limb twox[WN]; add_mod(twox, P->x, P->x, p);
    Limb x3[WN]; sub_mod(x3, lam2, twox, p);
    Limb dx[WN]; sub_mod(dx, P->x, x3, p);
    Limb t[WN]; mul_mod(t, lambda, dx, p);
    Limb y3[WN]; sub_mod(y3, t, P->y, p);
    for (int i = 0; i < WN; ++i) R->x[i] = x3[i];
    for (int i = 0; i < WN; ++i) R->y[i] = y3[i];
    R->infinity = false;
}

void point_add(Point* R, const Point* P, const Point* Q, const Limb p[WN]) {
    if (P->infinity) { *R = *Q; return; }
    if (Q->infinity) { *R = *P; return; }
    if (a_eq_b(P->x, Q->x)) {
        if (a_eq_b(P->y, Q->y) && !is_zero(P->y)) { point_double(R, P, p, p); return; }
        point_infinity(R);
        return;
    }
    Limb dy[WN]; sub_mod(dy, Q->y, P->y, p);
    Limb dx[WN]; sub_mod(dx, Q->x, P->x, p);
    Limb dinv[WN]; inv_mod(dinv, dx, p);
    Limb lambda[WN]; mul_mod(lambda, dy, dinv, p);
    Limb lam2[WN]; mul_mod(lam2, lambda, lambda, p);
    Limb x3[WN]; sub_mod(x3, lam2, P->x, p); sub_mod(x3, x3, Q->x, p);
    Limb d1[WN]; sub_mod(d1, P->x, x3, p);
    Limb t[WN]; mul_mod(t, lambda, d1, p);
    Limb y3[WN]; sub_mod(y3, t, P->y, p);
    for (int i = 0; i < WN; ++i) R->x[i] = x3[i];
    for (int i = 0; i < WN; ++i) R->y[i] = y3[i];
    R->infinity = false;
}

void point_mul(Point* R, const Point* P, const Limb k[WN], const Limb p[WN], const Limb a[WN]) {
    Point acc;
    point_infinity(&acc);
    Point cur = *P;
    for (int bit = 255; bit >= 0; --bit) {
        point_double(&acc, &acc, p, a);
        int limb = bit / 64;
        int w = bit % 64;
        if ((k[limb] >> w) & 1) point_add(&acc, &acc, &cur, p);
    }
    *R = acc;
}

bool on_curve(const Point* P, const Limb p[WN], const Limb aVal[WN], const Limb bVal[WN]) {
    if (P->infinity) return false;
    if (!a_lt_b(P->x, p) || !a_lt_b(P->y, p)) return false;
    Limb lhs[WN]; mul_mod(lhs, P->y, P->y, p);
    Limb x3[WN]; mul_mod(x3, P->x, P->x, p); mul_mod(x3, x3, P->x, p);
    Limb ax[WN]; mul_mod(ax, aVal, P->x, p);
    Limb rhs[WN]; add_mod(rhs, x3, ax, p); add_mod(rhs, rhs, bVal, p);
    return a_eq_b(lhs, rhs);
}

// ---- DER parsing ----

int parse_der_int(const std::vector<unsigned char>& der, int start, Limb out[WN]) {
    if (start + 2 > (int)der.size()) return -1;
    if (der[start] != 0x02) return -1;
    int len = der[start + 1];
    if (len <= 0 || len > 33) return -1;
    int body = start + 2;
    if (body + len > (int)der.size()) return -1;
    int offset = body;
    int nbytes = len;
    if (der[body] == 0x00) {
        if (len == 1) return -1;
        if ((der[body + 1] & 0x80) == 0) return -1;
        offset++;
        nbytes--;
    }
    if (nbytes > 32) return -1;
    // After any leading 0x00 padding is stripped, the value is necessarily
    // non-negative; do NOT re-check the sign bit here. (The redundant
    // leading-zero case was already rejected above.)
    unsigned char be[32];
    std::memset(be, 0, 32);
    for (int i = 0; i < nbytes; ++i) be[32 - nbytes + i] = der[offset + i];
    be_to_limbs(out, be);
    return body + len - start;
}

}  // namespace (anonymous)

void p256_order_bytes(unsigned char out[32]) {
    for (int i = 0; i < 32; ++i) out[i] = kN256[i];
}

bool verify_low_s_ecdsa_p256(const unsigned char* digest,
                             const unsigned char* pub_x,
                             const unsigned char* pub_y,
                             const std::vector<unsigned char>& sig_der) {
    if (!digest || !pub_x || !pub_y) return false;

    Limb p[WN]; be_to_limbs(p, kP256);
    Limb n[WN]; be_to_limbs(n, kN256);
    Limb Gx[WN]; be_to_limbs(Gx, kGx);
    Limb Gy[WN]; be_to_limbs(Gy, kGy);
    Limb b[WN]; be_to_limbs(b, kB256);
    Limb three[WN] = {3,0,0,0};
    Limb aVal[WN]; sub_mod(aVal, p, three, p);

    Point Q;
    Q.infinity = false;
    be_to_limbs(Q.x, pub_x);
    be_to_limbs(Q.y, pub_y);
    if (!on_curve(&Q, p, aVal, b)) return false;

    if (sig_der.size() < 8 || sig_der.size() > 72) return false;
    if (sig_der[0] != 0x30) return false;
    if (sig_der.size() > 2 && (int)sig_der[1] + 2 != (int)sig_der.size()) return false;
    int pos = 2;
    Limb r[WN], s[WN];
    int consumed = parse_der_int(sig_der, pos, r);
    if (consumed < 0) return false;
    pos += consumed;
    consumed = parse_der_int(sig_der, pos, s);
    if (consumed < 0) return false;
    pos += consumed;
    if (pos != (int)sig_der.size()) return false;

    if (is_zero(r) || is_zero(s)) return false;
    if (!a_lt_b(r, n) || !a_lt_b(s, n)) return false;

    // low-S mandatory: reject if s > n/2.
    Limb half[WN];
    {
        Limb ncopy[WN]; for (int i = 0; i < WN; ++i) ncopy[i] = n[i];
        Limb carry = 0;
        for (int i = WN - 1; i >= 0; --i) {
            Limb cur = ncopy[i];
            ncopy[i] = (cur >> 1) | (carry << 63);
            carry = cur & 1;
        }
        for (int i = 0; i < WN; ++i) half[i] = ncopy[i];
    }
    if (!a_lt_b(s, half)) {          // s >= half
        if (!a_eq_b(s, half)) return false;  // s > half -> high-S
    }

    Limb w[WN]; inv_mod(w, s, n);
    Limb z[WN]; be_to_limbs(z, digest);
    Limb u1[WN], u2[WN];
    mul_mod(u1, z, w, n);
    mul_mod(u2, r, w, n);

    Point G; G.infinity = false;
    for (int i = 0; i < WN; ++i) { G.x[i] = Gx[i]; G.y[i] = Gy[i]; }

    Point p1, p2, pp;
    point_mul(&p1, &G, u1, p, aVal);
    point_mul(&p2, &Q, u2, p, aVal);
    point_add(&pp, &p1, &p2, p);
    if (pp.infinity) return false;

    Limb v[WN];
    {
        Limb t[8];
        for (int i = 0; i < WN; ++i) t[i] = pp.x[i];
        for (int i = WN; i < 8; ++i) t[i] = 0;
        reduce_512_to_256(v, t, n);
    }
    return a_eq_b(v, r);
}

}  // namespace offline
}  // namespace aegisdrive



