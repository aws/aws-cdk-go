package previewawsroute53resolverevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.route53resolver@DNSFirewallBlock event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as route53resolver_events } from '@aws-cdk/mixins-preview/aws-route53resolver';
//   const dNSFirewallBlockProps: route53resolver_events.DNSFirewallBlock.DNSFirewallBlockProps = {
//     accountId: ['accountId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     firewallDomainListId: ['firewallDomainListId'],
//     firewallRuleAction: ['firewallRuleAction'],
//     firewallRuleGroupId: ['firewallRuleGroupId'],
//     lastObservedAt: ['lastObservedAt'],
//     queryClass: ['queryClass'],
//     queryName: ['queryName'],
//     queryType: ['queryType'],
//     resources: [{
//       resolverEndpointDetails: {
//         id: ['id'],
//       },
//       resolverNetworkInterfaceDetails: {
//         id: ['id'],
//       },
//       resourceType: ['resourceType'],
//     }],
//     srcAddr: ['srcAddr'],
//     srcPort: ['srcPort'],
//     transport: ['transport'],
//     vpcId: ['vpcId'],
//   };
//
// Experimental.
type DNSFirewallBlock_DNSFirewallBlockProps struct {
	// account-id property.
	//
	// Specify an array of string values to match this event if the actual value of account-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccountId *[]*string `field:"optional" json:"accountId" yaml:"accountId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// firewall-domain-list-id property.
	//
	// Specify an array of string values to match this event if the actual value of firewall-domain-list-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the FirewallDomainList reference.
	//
	// Experimental.
	FirewallDomainListId *[]*string `field:"optional" json:"firewallDomainListId" yaml:"firewallDomainListId"`
	// firewall-rule-action property.
	//
	// Specify an array of string values to match this event if the actual value of firewall-rule-action is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FirewallRuleAction *[]*string `field:"optional" json:"firewallRuleAction" yaml:"firewallRuleAction"`
	// firewall-rule-group-id property.
	//
	// Specify an array of string values to match this event if the actual value of firewall-rule-group-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FirewallRuleGroupId *[]*string `field:"optional" json:"firewallRuleGroupId" yaml:"firewallRuleGroupId"`
	// last-observed-at property.
	//
	// Specify an array of string values to match this event if the actual value of last-observed-at is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LastObservedAt *[]*string `field:"optional" json:"lastObservedAt" yaml:"lastObservedAt"`
	// query-class property.
	//
	// Specify an array of string values to match this event if the actual value of query-class is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	QueryClass *[]*string `field:"optional" json:"queryClass" yaml:"queryClass"`
	// query-name property.
	//
	// Specify an array of string values to match this event if the actual value of query-name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	QueryName *[]*string `field:"optional" json:"queryName" yaml:"queryName"`
	// query-type property.
	//
	// Specify an array of string values to match this event if the actual value of query-type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	QueryType *[]*string `field:"optional" json:"queryType" yaml:"queryType"`
	// resources property.
	//
	// Specify an array of string values to match this event if the actual value of resources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Resources *[]*DNSFirewallBlock_DnsFirewallBlockItem `field:"optional" json:"resources" yaml:"resources"`
	// src-addr property.
	//
	// Specify an array of string values to match this event if the actual value of src-addr is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SrcAddr *[]*string `field:"optional" json:"srcAddr" yaml:"srcAddr"`
	// src-port property.
	//
	// Specify an array of string values to match this event if the actual value of src-port is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SrcPort *[]*string `field:"optional" json:"srcPort" yaml:"srcPort"`
	// transport property.
	//
	// Specify an array of string values to match this event if the actual value of transport is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Transport *[]*string `field:"optional" json:"transport" yaml:"transport"`
	// vpc-id property.
	//
	// Specify an array of string values to match this event if the actual value of vpc-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VpcId *[]*string `field:"optional" json:"vpcId" yaml:"vpcId"`
}

