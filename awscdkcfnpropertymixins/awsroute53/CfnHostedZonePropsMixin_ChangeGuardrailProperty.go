package awsroute53


// A Change Guardrail setting for a hosted zone.
//
// When a guardrail is enabled, Route 53 blocks the corresponding change.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const changeGuardrailProperty: route53.CfnHostedZonePropsMixin.ChangeGuardrailProperty = {
//     name: 'name',
//     status: 'status',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changeguardrail.html
//
type CfnHostedZonePropsMixin_ChangeGuardrailProperty struct {
	// The name of the Change Guardrail.
	//
	// Valid values are ``NS_OCCLUSION_CHECK``, ``ALIAS_TARGET_CHECK``, ``ACTIVE_RECORD_CHECK``, and ``ACTIVE_DELEGATION_CHECK``. ``NS_OCCLUSION_CHECK`` is available on both the standard and advanced tiers; the other values are available only on the advanced tier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changeguardrail.html#cfn-route53-hostedzone-changeguardrail-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The status of the Change Guardrail.
	//
	// ``ENABLED`` makes Route 53 block the corresponding change; ``DISABLED`` turns the guardrail off.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changeguardrail.html#cfn-route53-hostedzone-changeguardrail-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

