package awsses

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMailManagerIngressPointPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cfnMailManagerIngressPointMixinProps: ses.CfnMailManagerIngressPointMixinProps = {
//     ingressPointConfiguration: {
//       secretArn: 'secretArn',
//       smtpPassword: 'smtpPassword',
//       tlsAuthConfiguration: {
//         trustStore: {
//           caContent: 'caContent',
//           crlContent: 'crlContent',
//           kmsKeyArn: 'kmsKeyArn',
//         },
//       },
//     },
//     ingressPointName: 'ingressPointName',
//     networkConfiguration: {
//       privateNetworkConfiguration: {
//         vpcEndpointId: 'vpcEndpointId',
//       },
//       publicNetworkConfiguration: {
//         ipType: 'ipType',
//       },
//     },
//     ruleSetId: 'ruleSetId',
//     statusToUpdate: 'statusToUpdate',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     tlsPolicy: 'tlsPolicy',
//     trafficPolicyId: 'trafficPolicyId',
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html
//
type CfnMailManagerIngressPointMixinProps struct {
	// The configuration of the ingress endpoint resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-ingresspointconfiguration
	//
	IngressPointConfiguration interface{} `field:"optional" json:"ingressPointConfiguration" yaml:"ingressPointConfiguration"`
	// A user friendly name for an ingress endpoint resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-ingresspointname
	//
	IngressPointName *string `field:"optional" json:"ingressPointName" yaml:"ingressPointName"`
	// The network type (IPv4-only, Dual-Stack, PrivateLink) of the ingress endpoint resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-networkconfiguration
	//
	NetworkConfiguration interface{} `field:"optional" json:"networkConfiguration" yaml:"networkConfiguration"`
	// The identifier of an existing rule set that you attach to an ingress endpoint resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-rulesetid
	//
	RuleSetId *string `field:"optional" json:"ruleSetId" yaml:"ruleSetId"`
	// The update status of an ingress endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-statustoupdate
	//
	StatusToUpdate *string `field:"optional" json:"statusToUpdate" yaml:"statusToUpdate"`
	// The tags used to organize, track, or control access for the resource.
	//
	// For example, { "tags": {"key1":"value1", "key2":"value2"} }.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-tlspolicy
	//
	TlsPolicy *string `field:"optional" json:"tlsPolicy" yaml:"tlsPolicy"`
	// The identifier of an existing traffic policy that you attach to an ingress endpoint resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-trafficpolicyid
	//
	TrafficPolicyId *string `field:"optional" json:"trafficPolicyId" yaml:"trafficPolicyId"`
	// The type of the ingress endpoint to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanageringresspoint.html#cfn-ses-mailmanageringresspoint-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

