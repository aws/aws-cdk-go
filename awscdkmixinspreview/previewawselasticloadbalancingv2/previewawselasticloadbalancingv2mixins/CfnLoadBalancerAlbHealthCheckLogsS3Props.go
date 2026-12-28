package previewawselasticloadbalancingv2mixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnLoadBalancerAlbHealthCheckLogsS3Props: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsOutputFormat.S3.PLAIN,
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsRecordFields.TYPE],
//   };
//
// Experimental.
type CfnLoadBalancerAlbHealthCheckLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnLoadBalancerAlbHealthCheckLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerAlbHealthCheckLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

