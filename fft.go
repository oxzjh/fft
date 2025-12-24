package fft

/*
void cdft(int, int, double *, int *, double *);
void rdft(int, int, double *, int *, double *);
void ddct(int, int, double *, int *, double *);
void ddst(int, int, double *, int *, double *);
void dfct(int, double *, double *, int *, double *);
void dfst(int, double *, double *, int *, double *);
*/
import "C"

func CDFT(n, isgn int, a []float64, ip []int32, w []float64) {
	C.cdft(C.int(n), C.int(isgn), (*C.double)(&a[0]), (*C.int)(&ip[0]), (*C.double)(&w[0]))
}

func RDFT(n, isgn int, a []float64, ip []int32, w []float64) {
	C.rdft(C.int(n), C.int(isgn), (*C.double)(&a[0]), (*C.int)(&ip[0]), (*C.double)(&w[0]))
}

func DDCT(n, isgn int, a []float64, ip []int32, w []float64) {
	C.ddct(C.int(n), C.int(isgn), (*C.double)(&a[0]), (*C.int)(&ip[0]), (*C.double)(&w[0]))
}

func DDST(n, isgn int, a []float64, ip []int32, w []float64) {
	C.ddst(C.int(n), C.int(isgn), (*C.double)(&a[0]), (*C.int)(&ip[0]), (*C.double)(&w[0]))
}

func DFCT(n int, a, t []float64, ip []int32, w []float64) {
	C.dfct(C.int(n), (*C.double)(&a[0]), (*C.double)(&t[0]), (*C.int)(&ip[0]), (*C.double)(&w[0]))
}

func DFST(n int, a, t []float64, ip []int32, w []float64) {
	C.dfst(C.int(n), (*C.double)(&a[0]), (*C.double)(&t[0]), (*C.int)(&ip[0]), (*C.double)(&w[0]))
}
