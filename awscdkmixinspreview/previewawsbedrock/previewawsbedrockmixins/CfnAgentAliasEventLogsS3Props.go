package previewawsbedrockmixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var keyRef IKeyRef
//
//   cfnAgentAliasEventLogsS3Props := &CfnAgentAliasEventLogsS3Props{
//   	EncryptionKey: keyRef,
//   	OutputFormat: awscdkmixinspreview.Mixins.CfnAgentAliasEventLogsOutputFormat.S3_PLAIN,
//   	RecordFields: &[]CfnAgentAliasEventLogsRecordFields{
//   		awscdkmixinspreview.*Mixins.CfnAgentAliasEventLogsRecordFields_RESOURCE_ID,
//   	},
//   }
//
// Experimental.
type CfnAgentAliasEventLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnAgentAliasEventLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentAliasEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

