import unittest
from checks import *
from engine import metrics


class Model(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.c=frozen()

    def test_transitions(self):
        z=transitions([0,1,2,1,0,2],[0,1,1,0,1,1],[0,1,2,3,4,6],[0,1,2,3,4,6],1)
        self.assertEqual(sum(map(sum,z)),1)
        self.assertEqual(z[1][2],1)
        from contract import corrected_matrix
        a=corrected_matrix([0,1,2],[False,True,True],[0,1,2],[0,1,2],1)
        self.assertGreater(a[1][2],a[1][0])
        self.assertTrue(all(math.isclose(sum(row),1.) for row in a))
        for avail in ([0,None],[0,2],[0,0]):
            self.assertEqual(sum(map(sum,transitions([0,1],[1,1],[0,1],avail,1))),0)

    def test_tail(self):
        self.assertEqual(tails([100,100,80]),(.2,.2))
        self.assertEqual(tails([100,100,100]),(0.,0.))

    def test_gaps(self):
        self.assertEqual(stop_fill(dict(qty=-1,stop=105),dict(high=114,open=111)),111)
        self.assertEqual(stop_fill(dict(qty=1,stop=95),dict(low=85,open=90)),90)
        self.assertEqual(risk_values([dict(qty=-2,entry=100,stop=98,initial_distance=5)]),(10,0,4,4))

    def test_original(self):
        self.assertEqual(len(plan_cases(self.c)),8)

    def test_shared_open_clock(self):
        spec=dict(seed=204060,kind='trend')
        w=world(spec)
        a=simulate(self.c,w,spec,'A0',BASE)
        for j,x in enumerate(a):
            if any(t[0]=='ETHUSDT' and t[-1]=='probe' for t in x['fills']):
                # A current BTC close may not change this ETH market execution.
                w[j]['BTCUSDT'][0]['close']*=.01
                b=simulate(self.c,w,spec,'A0',BASE)
                self.assertEqual(x['fills'],b[j]['fills'])
                return
        self.fail('missing probe fixture')

    def test_no_future(self):
        spec=dict(seed=204060,kind='trend')
        w=world(spec)
        a=simulate(self.c,w,spec,'A0',BASE)
        self.assertEqual(a[0]['fills'],[])
        self.assertEqual(a[-1]['lots'],[])
        self.assertTrue(any(x['fills'] for x in a))
        z=rebook(a,self.c.cfg['capital_usdt'])
        self.assertEqual(metrics(a,29.5)['tape'],metrics(z,29.5)['tape'])
        w[210:]=world(dict(seed=500,kind='shock'))[210:]
        self.assertEqual(a[:210],simulate(self.c,w,spec,'A0',BASE)[:210])
        b=simulate(self.c,w,spec,'A0',dict(STRESS,fail=1.))
        self.assertFalse(any(x['fills'] for x in b))
        self.assertTrue(any('MISSING_ETHUSDT' in x['flags'] for x in b))

if __name__=='__main__':
    unittest.main()
