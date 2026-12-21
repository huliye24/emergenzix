import unittest

from research.paper.forward_runner import Order, apply_slippage, simulate_forward


class ForwardRunnerTests(unittest.TestCase):
    def test_buy_slippage_increases_price(self) -> None:
        order = Order(id="1", instrument="BTCUSDT", side="buy", quantity=1.0, price=100.0)
        out = apply_slippage(order, 0.001)
        self.assertEqual(out.price, 100.1)

    def test_sell_slippage_decreases_price(self) -> None:
        order = Order(id="2", instrument="BTCUSDT", side="sell", quantity=1.0, price=100.0)
        out = apply_slippage(order, 0.001)
        self.assertEqual(out.price, 99.9)

    def test_forward_is_lazy_and_preserves_order(self) -> None:
        orders = [
            Order(id="a", instrument="BTCUSDT", side="buy", quantity=1.0, price=100.0),
            Order(id="b", instrument="ETHUSDT", side="sell", quantity=2.0, price=50.0),
        ]
        result = list(simulate_forward(orders, 0.0))
        self.assertEqual([o.id for o in result], ["a", "b"])


if __name__ == "__main__":
    unittest.main()
