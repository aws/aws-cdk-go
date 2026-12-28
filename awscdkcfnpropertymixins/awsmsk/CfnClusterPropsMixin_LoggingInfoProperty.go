package awsmsk


// You can configure your MSK cluster to send broker logs to different destination types.
//
// This is a container for the configuration details related to broker logs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const loggingInfoProperty: msk.CfnClusterPropsMixin.LoggingInfoProperty = {
//     authorizerLogs: {
//       cloudWatchLogs: {
//         enabled: false,
//         logGroup: 'logGroup',
//       },
//       firehose: {
//         deliveryStream: 'deliveryStream',
//         enabled: false,
//       },
//       s3: {
//         bucket: 'bucket',
//         enabled: false,
//         prefix: 'prefix',
//       },
//     },
//     brokerLogs: {
//       cloudWatchLogs: {
//         enabled: false,
//         logGroup: 'logGroup',
//       },
//       firehose: {
//         deliveryStream: 'deliveryStream',
//         enabled: false,
//       },
//       s3: {
//         bucket: 'bucket',
//         enabled: false,
//         prefix: 'prefix',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-logginginfo.html
//
type CfnClusterPropsMixin_LoggingInfoProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-logginginfo.html#cfn-msk-cluster-logginginfo-authorizerlogs
	//
	AuthorizerLogs interface{} `field:"optional" json:"authorizerLogs" yaml:"authorizerLogs"`
	// You can configure your MSK cluster to send broker logs to different destination types.
	//
	// This configuration specifies the details of these destinations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-logginginfo.html#cfn-msk-cluster-logginginfo-brokerlogs
	//
	BrokerLogs interface{} `field:"optional" json:"brokerLogs" yaml:"brokerLogs"`
}

