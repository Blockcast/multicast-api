package api

import "encoding/xml"

// FState represents the state of a file in the multicast transport
type FState int32

const (
	NOTWANTED FState = iota
	CLOSED
	SENDING
	WANTED
	NEEDSREPAIR
	RECEIVING
	REPAIRING
	ERROR
	FINISHED
	PUSHED
)

func (s FState) String() string {
	switch s {
	case NOTWANTED:
		return "NOTWANTED"
	case SENDING:
		return "SENDING"
	case WANTED:
		return "WANTED"
	case RECEIVING:
		return "RECEIVING"
	case REPAIRING:
		return "REPAIRING"
	case NEEDSREPAIR:
		return "NEEDSREPAIR"
	case ERROR:
		return "ERROR"
	case FINISHED:
		return "FINISHED"
	case PUSHED:
		return "PUSHED"
	case CLOSED:
		return "CLOSED"
	default:
		return "UNKNOWN"
	}
}

// BlockcastReceptionReport represents a reception report for Blockcast multicast sessions
// It extends the standard 3GPP reception report format with Blockcast-specific extensions
type BlockcastReceptionReport struct {
	XMLName           xml.Name                   `xml:"urn:3gpp:metadata:2008:MBMS:receptionreport receptionReport" json:"-"`
	XmlnsBc           string                     `xml:"xmlns:bc,attr" json:"xmlnsBc,omitempty"`
	StatisticalReport BlockcastStatisticalReport `xml:"statisticalReport" json:"statisticalReport"`
}

// BlockcastStatisticalReport contains statistical information about a Blockcast multicast session
// This type extends the standard 3GPP statistical report with Blockcast-specific metrics
type BlockcastStatisticalReport struct {
	// Standard 3GPP StaR attributes
	SessionType string `xml:"sessionType,attr,omitempty" json:"sessionType,omitempty" db:"session_type"`
	ServiceID   string `xml:"serviceId,attr,omitempty" json:"serviceId,omitempty" db:"service_id"`
	// TransportProtocol is the delivery transport of the reported session. Empty reads as ROUTE.
	TransportProtocol TransportProtocolType `xml:"urn:blockcast:metadata:2024:MBMS:extensions transportProtocol,attr,omitempty" json:"transportProtocol,omitempty" db:"transport_protocol"`

	// Blockcast extensions (urn:blockcast:metadata:2024:MBMS:extensions namespace)
	SessionDescription string `xml:"urn:blockcast:metadata:2024:MBMS:extensions sessionDescription,attr,omitempty" json:"sessionDescription,omitempty" db:"session_description"`
	SchemaVersion      string `xml:"urn:blockcast:metadata:2024:MBMS:extensions schemaVersion,attr,omitempty" json:"schemaVersion,omitempty" db:"schema_version"`
	TimeJoinedSession  string `xml:"urn:blockcast:metadata:2024:MBMS:extensions timeJoinedSession,attr,omitempty" json:"timeJoinedSession,omitempty" db:"time_joined_session"`

	// Object counts
	TotalCount  uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions totalCount,attr,omitempty" json:"totalCount,omitempty" db:"total_count"`
	RcvSrcCount uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rcvSrcCount,attr,omitempty" json:"rcvSrcCount,omitempty" db:"rcv_src_count"`
	RcvRprCount uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rcvRprCount,attr,omitempty" json:"rcvRprCount,omitempty" db:"rcv_rpr_count"`
	SentCount   uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions sentCount,attr,omitempty" json:"sentCount,omitempty" db:"sent_count"`
	RprCount    uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rprCount,attr,omitempty" json:"rprCount,omitempty" db:"rpr_count"`

	// Byte counts
	SentBytes   uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions sentBytes,attr,omitempty" json:"sentBytes,omitempty" db:"sent_bytes"`
	RprBytes    uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rprBytes,attr,omitempty" json:"rprBytes,omitempty" db:"rpr_bytes"`
	RcvSrcBytes uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rcvSrcBytes,attr,omitempty" json:"rcvSrcBytes,omitempty" db:"rcv_src_bytes"`
	RcvRprBytes uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rcvRprBytes,attr,omitempty" json:"rcvRprBytes,omitempty" db:"rcv_rpr_bytes"`
	HitBytes    uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions hitBytes,attr,omitempty" json:"hitBytes,omitempty" db:"hit_bytes"`
	MissBytes   uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions missBytes,attr,omitempty" json:"missBytes,omitempty" db:"miss_bytes"`

	// Error counts and bytes
	RcvErrCount uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rcvErrCount,attr,omitempty" json:"rcvErrCount,omitempty" db:"rcv_err_count"`
	RcvErrBytes uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions rcvErrBytes,attr,omitempty" json:"rcvErrBytes,omitempty" db:"rcv_err_bytes"`
	DupErrCount uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions dupErrCount,attr,omitempty" json:"dupErrCount,omitempty" db:"dup_err_count"`
	DupErrBytes uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions dupErrBytes,attr,omitempty" json:"dupErrBytes,omitempty" db:"dup_err_bytes"`

	// FEC headroom (BLO-53097). TS 26.346 §9.4 measures reception after FEC, so
	// these are the only numbers that show how much repair a rescued block used.
	// FecBlocksRecovered: blocks FEC rebuilt that source delivery had not
	// supplied. FecDecodeErrors: failed decode attempts (checksum mismatch and
	// similar), NOT blocks short of K symbols — those are the StaR-all
	// failed-block lists on each fileURI; a retried block can count more than
	// once. RecoveredBytes: source bytes FEC reconstructed.
	FecBlocksRecovered uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions fecBlocksRecovered,attr,omitempty" json:"fecBlocksRecovered,omitempty" db:"fec_blocks_recovered"`
	FecDecodeErrors    uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions fecDecodeErrors,attr,omitempty" json:"fecDecodeErrors,omitempty" db:"fec_decode_errors"`
	RecoveredBytes     uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions recoveredBytes,attr,omitempty" json:"recoveredBytes,omitempty" db:"recovered_bytes"`
	// ResendBytes (BLO-58877): file bytes filled by a multicast source re-send
	// (NACK repair or a later carousel pass) — source bytes that landed behind
	// the object's received high-water mark and were not already held. Disjoint
	// from RecoveredBytes (FEC) and RprBytes (unicast repair), so first-pass
	// bytes = file size - ResendBytes - RecoveredBytes - RprBytes.
	ResendBytes uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions resendBytes,attr,omitempty" json:"resendBytes,omitempty" db:"resend_bytes"`

	// Rate and file information
	RcvRate  float64            `xml:"urn:blockcast:metadata:2024:MBMS:extensions rcvRate,attr,omitempty" json:"rcvRate,omitempty" db:"rcv_rate"`
	FileURIs []BlockcastFileURI `xml:"fileURI,omitempty" json:"fileURIs,omitempty" db:"file_uris"`
}

// BlockcastFileURI represents information about a single file in the reception report
type BlockcastFileURI struct {
	URI              string `xml:",chardata" json:"uri"`
	ReceptionSuccess *bool  `xml:"receptionSuccess,attr,omitempty"`
	// StaR-all / StaR-only (TS 26.346 §9.4.6): one entry per source block the
	// receiver failed to receive, counted before unicast repair, as an
	// xs:unsignedLong space-separated vector (unsignedLongVectorType). The two
	// lists are index-aligned.
	ReceivedSymbolsForFailedBlocks string `xml:"receivedSymbolsForFailedBlocks,attr,omitempty" json:"receivedSymbolsForFailedBlocks,omitempty"`
	TotalSymbolsForFailedBlocks    string `xml:"totalSymbolsForFailedBlocks,attr,omitempty" json:"totalSymbolsForFailedBlocks,omitempty"`

	// Custom Blockcast extensions
	TOI            uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions toi,attr,omitempty" json:"toi,omitempty"`
	RangeReceived  string `xml:"urn:blockcast:metadata:2024:MBMS:extensions rangeReceived,attr,omitempty" json:"rangeReceived,omitempty"`
	TransferLength uint64 `xml:"urn:blockcast:metadata:2024:MBMS:extensions transferLength,attr,omitempty" json:"transferLength,omitempty"`
	FileState      FState `xml:"urn:blockcast:metadata:2024:MBMS:extensions fileState,attr,omitempty" json:"fileState,omitempty"`
}
