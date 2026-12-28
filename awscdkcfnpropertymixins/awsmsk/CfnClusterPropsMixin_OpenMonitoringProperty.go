package awsmsk


// JMX and Node monitoring for the MSK cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const openMonitoringProperty: msk.CfnClusterPropsMixin.OpenMonitoringProperty = {
//     prometheus: {
//       jmxExporter: {
//         enabledInBroker: false,
//       },
//       nodeExporter: {
//         enabledInBroker: false,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-openmonitoring.html
//
type CfnClusterPropsMixin_OpenMonitoringProperty struct {
	// Prometheus exporter settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-openmonitoring.html#cfn-msk-cluster-openmonitoring-prometheus
	//
	Prometheus interface{} `field:"optional" json:"prometheus" yaml:"prometheus"`
}

