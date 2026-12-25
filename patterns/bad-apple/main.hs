import Control.Concurrent (threadDelay)
import System.IO
import Text.Printf (printf)

ledCount, fps :: Int
ledCount = 1000
fps      = 60

color :: Int -> Int -> String
color t i = printf "%02x%02x%02x" v (255 - v) (0 :: Int)
  where v = (i + t) `mod` 256

frame :: Int -> String
frame t = '#' : concatMap (color t) [0 .. ledCount - 1]

loop :: Int -> IO ()
loop t = do
  putStrLn (frame t)
  hFlush stdout                       -- required: GHC won't flush for you on a pipe
  threadDelay (1000000 `div` fps)
  -- loop (t + 1)

main :: IO ()
main = do
  hSetBuffering stdout (BlockBuffering Nothing)
  putStrLn $ "#{\"version\": 0, \"led_count\": " ++ show ledCount
          ++ ", \"fps\": " ++ show fps ++ "}"
  hFlush stdout
  loop 0
