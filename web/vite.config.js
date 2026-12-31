// Split vendor libraries into separate cacheable chunks for faster initial load.
export default {
  build: {
    chunkSizeWarningLimit: 600,
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            { name: "three", test: /node_modules[\\/]three[\\/]/ },
            { name: "qr", test: /node_modules[\\/](jsqr|qrcode)[\\/]/ },
          ],
        },
      },
    },
  },
};
