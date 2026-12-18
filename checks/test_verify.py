import unittest
from ipaddress import ip_address
from verify import check

ref = ('NOERROR',{ip_address('192.0.2.1')},1)
empty = ('NOERROR',set(),1)
nx = ('NXDOMAIN',set(),1)
zero = ('NOERROR',{ip_address('::')},1)


class Verdict(unittest.TestCase):
    def test_baseline(self):
        for bad in (nx, empty, zero):
            self.assertEqual(check(bad,nx,'nxdomain'),'INCONCLUSIVE')

    def test_allow(self):
        self.assertEqual(check(ref,ref,'allow'),'PASS')
        for wrong in (empty,nx,zero,('NOERROR',{ip_address('192.0.2.2')},1)):
            self.assertEqual(check(ref,wrong,'allow'),'FAIL')

    def test_modes(self):
        cases = {'nxdomain':nx,'nodata':empty,'zero':zero}
        for mode in cases:
            for key,reply in cases.items():
                self.assertEqual(check(ref,reply,mode),'PASS' if mode==key else 'FAIL')

    def test_failure(self):
        for mode in ('allow','nxdomain','nodata','zero'):
            for error in ('REFUSED','SERVFAIL','FORMERR'):
                self.assertEqual(check(ref,(error,set(),1),mode),'FAIL')
