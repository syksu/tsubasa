// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package relay

// growBuffer asks for a socket buffer of udpSocketBuffer and returns the size
// it got (0 for none). Linux gives what it can of any request (clamping to its
// limit rather than refusing).
func growBuffer(set func(bytes int) error) int {
	if set(udpSocketBuffer) == nil {
		return udpSocketBuffer
	}
	return 0
}
