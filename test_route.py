import unittest
from route import Retry, allowed_navigation, preflight_args

class RoutePolicyTest(unittest.TestCase):
    def test_network_only_before_commit(self):
        r=Retry("second")
        self.assertEqual(r.take(True),"second")
        self.assertEqual(r.take(True),"")
        r=Retry("second"); r.commit()
        self.assertEqual(r.take(True),"")
        self.assertEqual(Retry("second").take(False),"")
    def test_preflight_has_no_direct_route(self):
        args=preflight_args("https://example.org/","socks5://127.0.0.1:1080")
        self.assertEqual(args[args.index("--proxy")+1],"socks5h://127.0.0.1:1080")
        self.assertEqual(args[args.index("--noproxy")+1],"")
        self.assertIn("--head",args)
    def test_navigation_policy(self):
        for u in ("file:///tmp/a","https://a:secret@example.org","http://example.org","https://127.0.0.1","https://a.local","https://example.org:4443","https://example.org\\@x.org"):
            self.assertFalse(allowed_navigation(u),u)
        self.assertTrue(allowed_navigation("https://example.org/some/page?q=1"))

